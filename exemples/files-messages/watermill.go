package main

// Section 4 : le traitement des messages avec Watermill. Le routeur reçoit les
// messages, appelle le gestionnaire, et applique des middlewares : Retry
// réessaie, PoisonQueue envoie dans une file à part ce qui échoue encore.

import (
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/IBM/sarama"
	"github.com/ThreeDotsLabs/watermill"
	"github.com/ThreeDotsLabs/watermill-kafka/v3/pkg/kafka"
	"github.com/ThreeDotsLabs/watermill/message"
	"github.com/ThreeDotsLabs/watermill/message/router/middleware"
	"github.com/twmb/franz-go/pkg/kadm"
)

type expedition struct {
	Commande string `json:"commande"`
}

func publieur() message.Publisher {
	pub, err := kafka.NewPublisher(kafka.PublisherConfig{
		Brokers: []string{courtier}, Marshaler: kafka.DefaultMarshaler{},
	}, watermill.NopLogger{})
	verifier(err)
	return pub
}

func abonne(groupe string) message.Subscriber {
	cfg := kafka.DefaultSaramaSubscriberConfig()
	cfg.Consumer.Offsets.Initial = sarama.OffsetOldest
	sub, err := kafka.NewSubscriber(kafka.SubscriberConfig{
		Brokers: []string{courtier}, Unmarshaler: kafka.DefaultMarshaler{},
		OverwriteSaramaConfig: cfg, ConsumerGroup: groupe, NackResendSleep: 10 * time.Millisecond,
	}, watermill.NopLogger{})
	verifier(err)
	return sub
}

// compteurs suit ce que voit le gestionnaire.
type compteurs struct {
	mu       sync.Mutex
	expedies []string
	essaisC3 int
}

func (c *compteurs) gestionnaire(msg *message.Message) error {
	var e expedition
	if err := json.Unmarshal(msg.Payload, &e); err != nil {
		c.mu.Lock()
		c.essaisC3++
		c.mu.Unlock()
		return fmt.Errorf("message illisible : %w", err)
	}
	c.mu.Lock()
	c.expedies = append(c.expedies, e.Commande)
	c.mu.Unlock()
	return nil
}

func (c *compteurs) etat() (int, int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.expedies), c.essaisC3
}

// lancer fait tourner un routeur jusqu'à ce que fini soit vrai, ou au plus 3 s.
func lancer(groupe string, mw []message.HandlerMiddleware, c *compteurs, fini func() bool) {
	routeur, err := message.NewRouter(message.RouterConfig{}, watermill.NopLogger{})
	verifier(err)
	routeur.AddMiddleware(mw...)
	routeur.AddConsumerHandler("expedier", "expeditions", abonne(groupe), c.gestionnaire)
	go func() { verifier(routeur.Run(ctx)) }()
	<-routeur.Running()
	for debut := time.Now(); !fini() && time.Since(debut) < 3*time.Second; {
		time.Sleep(20 * time.Millisecond)
	}
	time.Sleep(300 * time.Millisecond)
	verifier(routeur.Close())
}

func empoisonne(adm *kadm.Client) {
	creerTopic(adm, "expeditions", 1)
	creerTopic(adm, "expeditions.morts", 1)
	pub := publieur()
	defer pub.Close()
	for i := 1; i <= 6; i++ {
		v := fmt.Sprintf(`{"commande": "c%d"}`, i)
		if i == 3 {
			v = `{"commande": c3` // un producteur bogué
		}
		verifier(pub.Publish("expeditions", message.NewMessage(watermill.NewUUID(), []byte(v))))
	}
	fmt.Println(`6 expéditions publiées ; la 3e est illisible : {"commande": c3`)

	// Sans file des messages morts : Retry réessaie, puis le message est
	// rejeté (nack) et relivré, sans fin. Les suivants attendent.
	naif := &compteurs{}
	lancer("expedition-sans-morts", []message.HandlerMiddleware{
		middleware.Retry{MaxRetries: 2, InitialInterval: time.Millisecond}.Middleware,
	}, naif, func() bool { _, essais := naif.etat(); return essais > 30 })
	n, essais := naif.etat()
	if essais > 30 {
		fmt.Printf("Retry seul         : %d expédiés, c3 essayé plus de 30 fois, c4 à c6 bloqués derrière lui\n", n)
	} else {
		fmt.Printf("Retry seul         : %d expédiés, c3 essayé %d fois\n", n, essais)
	}

	// Avec PoisonQueue autour de Retry : 3 essais, puis expeditions.morts.
	poison, err := middleware.PoisonQueue(pub, "expeditions.morts")
	verifier(err)
	avec := &compteurs{}
	lancer("expedition", []message.HandlerMiddleware{
		poison,
		middleware.Retry{MaxRetries: 2, InitialInterval: time.Millisecond}.Middleware,
	}, avec, func() bool { n, _ := avec.etat(); return n == 5 })
	n, essais = avec.etat()
	fmt.Printf("PoisonQueue, Retry : %d expédiés (%v), c3 essayé %d fois puis mis de côté\n", n, avec.expedies, essais)

	mort := lire("expeditions.morts", 1)[0]
	fmt.Printf("dans expeditions.morts : %s\n", mort.Value)
	for _, h := range mort.Headers {
		switch h.Key {
		case middleware.ReasonForPoisonedKey, middleware.PoisonedTopicKey, middleware.PoisonedHandlerKey:
			fmt.Printf("  %-16s : %s\n", h.Key, h.Value)
		}
	}
}
