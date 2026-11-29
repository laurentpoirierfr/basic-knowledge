// Démonstration du chapitre II.6 : files de messages en pratique, avec
// Redpanda (protocole Kafka) et le client Go franz-go.
//
//  1. La clé choisit la partition : l'ordre est garanti par clé, pas au-delà.
//  2. Un groupe de consommateurs se partage les partitions.
//  3. Au moins une fois : un consommateur tombe avant de valider sa position.
//  4. Un message empoisonné, et la file des messages morts, avec Watermill
//     (watermill.go).
//  5. Un nouveau service relit l'historique.
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/twmb/franz-go/pkg/kadm"
	"github.com/twmb/franz-go/pkg/kgo"
)

var (
	ctx      = context.Background()
	courtier = os.Getenv("COURTIER")
)

func verifier(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

func client(opts ...kgo.Opt) *kgo.Client {
	cl, err := kgo.NewClient(append([]kgo.Opt{kgo.SeedBrokers(courtier)}, opts...)...)
	verifier(err)
	return cl
}

func creerTopic(adm *kadm.Client, nom string, partitions int32) {
	_, err := adm.CreateTopic(ctx, partitions, 1, nil, nom)
	verifier(err)
}

func produire(cl *kgo.Client, r *kgo.Record) {
	verifier(cl.ProduceSync(ctx, r).FirstErr())
}

// lire consomme n messages d'un topic, sans groupe, depuis le début.
func lire(topic string, n int) []*kgo.Record {
	cl := client(kgo.ConsumeTopics(topic), kgo.ConsumeResetOffset(kgo.NewOffset().AtStart()))
	defer cl.Close()
	var recus []*kgo.Record
	for len(recus) < n {
		f := cl.PollFetches(ctx)
		verifier(f.Err())
		recus = append(recus, f.Records()...)
	}
	return recus
}

// --- 1. La clé et l'ordre -----------------------------------------------------

func ordre(adm *kadm.Client, prod *kgo.Client) {
	creerTopic(adm, "commandes", 3)
	for _, etape := range []string{"CREEE", "PAYEE", "EXPEDIEE"} {
		for _, c := range []string{"c1", "c2", "c3", "c4"} {
			produire(prod, &kgo.Record{Topic: "commandes", Key: []byte(c), Value: []byte(etape)})
		}
	}
	fmt.Println("12 événements produits, dans l'ordre : c1 CREEE, c2 CREEE, c3 CREEE, c4 CREEE, c1 PAYEE, …")
	parPartition := map[int32][]string{}
	for _, r := range lire("commandes", 12) {
		parPartition[r.Partition] = append(parPartition[r.Partition], fmt.Sprintf("%s %s", r.Key, r.Value))
	}
	for p := range int32(3) {
		fmt.Printf("partition %d : %s\n", p, strings.Join(parPartition[p], ", "))
	}
}

// --- 2. Le groupe de consommateurs --------------------------------------------

type membre struct {
	nom        string
	mu         sync.Mutex
	partitions []int32
	cl         *kgo.Client
}

func (m *membre) liste() []int32 {
	m.mu.Lock()
	defer m.mu.Unlock()
	l := slices.Clone(m.partitions)
	slices.Sort(l)
	return l
}

func rejoindre(nom string) *membre {
	m := &membre{nom: nom}
	m.cl = client(kgo.ConsumerGroup("facturation"), kgo.ConsumeTopics("commandes"),
		kgo.OnPartitionsAssigned(func(_ context.Context, _ *kgo.Client, a map[string][]int32) {
			m.mu.Lock()
			m.partitions = append(m.partitions, a["commandes"]...)
			m.mu.Unlock()
		}),
		kgo.OnPartitionsRevoked(func(_ context.Context, _ *kgo.Client, r map[string][]int32) {
			m.mu.Lock()
			m.partitions = slices.DeleteFunc(m.partitions, func(p int32) bool { return slices.Contains(r["commandes"], p) })
			m.mu.Unlock()
		}))
	go func() {
		for {
			if f := m.cl.PollFetches(ctx); f.IsClientClosed() {
				return
			}
		}
	}()
	return m
}

// stable attend que les membres se partagent exactement les 3 partitions.
func stable(membres []*membre) {
	for range 300 {
		total, actifs := 0, 0
		for _, m := range membres {
			if n := len(m.liste()); n > 0 {
				total += n
				actifs++
			}
		}
		if total == 3 && actifs == min(len(membres), 3) {
			time.Sleep(500 * time.Millisecond)
			return
		}
		time.Sleep(100 * time.Millisecond)
	}
	log.Fatal("le groupe ne se stabilise pas")
}

func groupe() {
	var membres []*membre
	for _, nom := range []string{"A", "B", "C", "D"} {
		membres = append(membres, rejoindre(nom))
		stable(membres)
		var parts []string
		for _, m := range membres {
			parts = append(parts, fmt.Sprintf("%s %d", m.nom, len(m.liste())))
		}
		fmt.Printf("%d consommateur(s) dans le groupe facturation : partitions par consommateur : %s\n",
			len(membres), strings.Join(parts, ", "))
	}
	for _, m := range membres {
		m.cl.Close()
	}
}

// --- 3. Au moins une fois -----------------------------------------------------

func auMoinsUneFois(adm *kadm.Client, prod *kgo.Client) {
	creerTopic(adm, "paiements", 1)
	for i := 1; i <= 10; i++ {
		produire(prod, &kgo.Record{Topic: "paiements", Key: fmt.Appendf(nil, "c%d", i),
			Value:   []byte(`{"montantCentimes": 4990}`),
			Headers: []kgo.RecordHeader{{Key: "id", Value: fmt.Appendf(nil, "evt-%02d", i)}}})
	}

	recus, naifs := 0, 0
	dejaTraites := map[string]bool{} // en production : une table, dans la même transaction que l'effet
	idempotents := 0
	traiter := func(r *kgo.Record) {
		recus++
		naifs++ // le consommateur naïf débite à chaque message reçu
		id := string(r.Headers[0].Value)
		if !dejaTraites[id] {
			dejaTraites[id] = true
			idempotents++
		}
	}

	consommateur := func() *kgo.Client {
		return client(kgo.ConsumerGroup("comptabilite"), kgo.ConsumeTopics("paiements"),
			kgo.ConsumeResetOffset(kgo.NewOffset().AtStart()), kgo.DisableAutoCommit())
	}

	// Le premier traite les 10 messages, mais ne valide sa position qu'après le 6e…
	premier := consommateur()
	for n := 0; n < 10; {
		f := premier.PollFetches(ctx)
		verifier(f.Err())
		for _, r := range f.Records() {
			traiter(r)
			n++
			if n == 6 {
				verifier(premier.CommitRecords(ctx, r))
			}
		}
	}
	premier.Close() // … puis tombe, sans valider les 4 suivants.
	fmt.Println("le premier consommateur traite les messages 1 à 10, valide sa position après le 6e, puis tombe")

	second := consommateur()
	for n := 0; n < 4; {
		f := second.PollFetches(ctx)
		verifier(f.Err())
		for _, r := range f.Records() {
			traiter(r)
			n++
			verifier(second.CommitRecords(ctx, r))
		}
	}
	second.Close()
	fmt.Printf("le second reprend à la position validée : messages reçus au total %d\n", recus)
	fmt.Printf("débits du consommateur naïf          : %d, dont %d en double\n", naifs, naifs-10)
	fmt.Printf("débits avec déduplication par id     : %d\n", idempotents)
}

// --- 5. Relire l'historique ---------------------------------------------------

func relire() {
	cl := client(kgo.ConsumerGroup("statistiques"), kgo.ConsumeTopics("commandes"),
		kgo.ConsumeResetOffset(kgo.NewOffset().AtStart()))
	defer cl.Close()
	payees := 0
	for n := 0; n < 12; {
		f := cl.PollFetches(ctx)
		verifier(f.Err())
		for _, r := range f.Records() {
			n++
			if string(r.Value) == "PAYEE" {
				payees++
			}
		}
	}
	fmt.Printf("un nouveau groupe, statistiques, démarre au début du topic commandes : 12 événements relus, %d commandes payées\n", payees)
}

func main() {
	prod := client()
	defer prod.Close()
	adm := kadm.NewClient(prod)

	fmt.Println("=== 1. La clé choisit la partition : topic commandes, 3 partitions")
	ordre(adm, prod)
	fmt.Println("\n=== 2. Un groupe de consommateurs se partage les partitions")
	groupe()
	fmt.Println("\n=== 3. Au moins une fois : un consommateur tombe avant de valider sa position")
	auMoinsUneFois(adm, prod)
	fmt.Println("\n=== 4. Un message empoisonné (Watermill : routeur, Retry, PoisonQueue)")
	empoisonne(adm)
	fmt.Println("\n=== 5. Relire l'historique")
	relire()
}
