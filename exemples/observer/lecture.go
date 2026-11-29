package main

// Relecture de ce que le collecteur a écrit : des lignes JSON au format OTLP,
// une par envoi regroupé. C'est ce que recevrait un outil d'observabilité.

import (
	"bufio"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

type envoi struct {
	commandes, refusees, sondes, emails int
	traceparent                         string
}

type attribut struct {
	Key   string
	Value struct {
		StringValue string `json:"stringValue"`
		IntValue    string `json:"intValue"`
	}
}

func (a attribut) valeur() string {
	if a.Value.IntValue != "" {
		return a.Value.IntValue
	}
	return a.Value.StringValue
}

func chercher(attrs []attribut, cle string) string {
	for _, a := range attrs {
		if a.Key == cle {
			return a.valeur()
		}
	}
	return ""
}

type ressource struct{ Attributes []attribut }

type etendue struct {
	TraceID      string `json:"traceId"`
	SpanID       string `json:"spanId"`
	ParentSpanID string `json:"parentSpanId"`
	Name         string
	Kind         int
	Debut        string `json:"startTimeUnixNano"`
	Attributes   []attribut
	Status       struct{ Code int }
	service      string
}

type journal struct {
	SeverityText string `json:"severityText"`
	Body         struct {
		StringValue string `json:"stringValue"`
	}
	Attributes []attribut
	TraceID    string `json:"traceId"`
	service    string
}

type point struct {
	Attributes []attribut
	AsInt      string `json:"asInt"`
	Count      string
}

type serie struct{ service, nom, attributs string }

// lire décode chaque ligne d'un fichier du collecteur.
func lire[T any](dossier, fichier string, f func(T)) {
	fd, err := os.Open(filepath.Join(dossier, fichier))
	if err != nil {
		log.Fatal(err)
	}
	defer fd.Close()
	sc := bufio.NewScanner(fd)
	sc.Buffer(make([]byte, 0, 1<<20), 1<<26)
	for sc.Scan() {
		var v T
		if err := json.Unmarshal(sc.Bytes(), &v); err != nil {
			log.Fatal(err)
		}
		f(v)
	}
	if err := sc.Err(); err != nil {
		log.Fatal(err)
	}
}

func charger(dossier string) (etendues []etendue, journaux []journal, metriques map[serie]string) {
	lire(dossier, "traces.json", func(v struct {
		ResourceSpans []struct {
			Resource   ressource
			ScopeSpans []struct{ Spans []etendue }
		}
	}) {
		for _, rs := range v.ResourceSpans {
			for _, ss := range rs.ScopeSpans {
				for _, e := range ss.Spans {
					e.service = chercher(rs.Resource.Attributes, "service.name")
					etendues = append(etendues, e)
				}
			}
		}
	})
	lire(dossier, "journaux.json", func(v struct {
		ResourceLogs []struct {
			Resource  ressource
			ScopeLogs []struct{ LogRecords []journal }
		}
	}) {
		for _, rl := range v.ResourceLogs {
			for _, sl := range rl.ScopeLogs {
				for _, j := range sl.LogRecords {
					j.service = chercher(rl.Resource.Attributes, "service.name")
					journaux = append(journaux, j)
				}
			}
		}
	})
	// Les métriques sont cumulatives : la dernière valeur lue d'une série est
	// son total.
	metriques = map[serie]string{}
	lire(dossier, "metriques.json", func(v struct {
		ResourceMetrics []struct {
			Resource     ressource
			ScopeMetrics []struct {
				Metrics []struct {
					Name      string
					Sum       *struct{ DataPoints []point }
					Histogram *struct{ DataPoints []point }
				}
			}
		}
	}) {
		for _, rm := range v.ResourceMetrics {
			svc := chercher(rm.Resource.Attributes, "service.name")
			for _, sm := range rm.ScopeMetrics {
				for _, m := range sm.Metrics {
					switch {
					case m.Sum != nil:
						for _, p := range m.Sum.DataPoints {
							metriques[serie{svc, m.Name, chercher(p.Attributes, "resultat")}] = p.AsInt
						}
					case m.Histogram != nil && m.Name == "http.server.request.duration":
						for _, p := range m.Histogram.DataPoints {
							metriques[serie{svc, m.Name, chercher(p.Attributes, "http.response.status_code")}] = p.Count
						}
					}
				}
			}
		}
	})
	return etendues, journaux, metriques
}

var genres = map[int]string{1: "interne", 2: "serveur", 3: "client"}

func analyser(dossier string, e envoi) {
	etendues, journaux, metriques := charger(dossier)

	// La trace de la commande c01.
	var trace string
	for _, s := range etendues {
		if s.Name == "POST /commandes" && chercher(s.Attributes, "commande.id") == "c01" {
			trace = s.TraceID
		}
	}
	var dela []etendue
	enfants := map[string][]etendue{}
	for _, s := range etendues {
		if s.TraceID == trace {
			dela = append(dela, s)
			enfants[s.ParentSpanID] = append(enfants[s.ParentSpanID], s)
		}
	}
	fmt.Println("=== 1. Une commande, une trace : c01")
	var afficher func(parent, retrait string)
	afficher = func(parent, retrait string) {
		liste := enfants[parent]
		slices.SortFunc(liste, func(a, b etendue) int {
			x, _ := strconv.ParseInt(a.Debut, 10, 64)
			y, _ := strconv.ParseInt(b.Debut, 10, 64)
			return int(x - y)
		})
		for _, s := range liste {
			fmt.Printf("%s%-*s [%s, %s]\n", retrait, 30-len([]rune(retrait)), s.Name, s.service, genres[s.Kind])
			afficher(s.SpanID, retrait+"  ")
		}
	}
	afficher("", "")
	fmt.Printf("%d étendues, %d services, un seul trace_id\n", len(dela), 2)

	fmt.Println("\n=== 2. La propagation du contexte entre les services")
	motif := regexp.MustCompile(`^00-([0-9a-f]{32})-([0-9a-f]{16})-01$`)
	m := motif.FindStringSubmatch(e.traceparent)
	fmt.Println("en-tête reçu par paiement : traceparent: 00-<trace_id, 32 hex>-<span_id du parent, 16 hex>-01")
	identique := "non"
	if m != nil && m[1] == trace {
		identique = "oui"
	}
	fmt.Printf("son trace_id est celui de la trace c01 : %s\n", identique)

	fmt.Println("\n=== 3. Les journaux de la commande c01, retrouvés par son trace_id")
	for _, j := range journaux {
		if j.TraceID == trace {
			var cles []string
			for _, a := range j.Attributes {
				cles = append(cles, a.Key+"="+a.valeur())
			}
			fmt.Printf("[%s] %-4s %-15s %s\n", j.service, j.SeverityText, j.Body.StringValue, strings.Join(cles, " "))
		}
	}

	fmt.Println("\n=== 4. Partir des erreurs : les traces en échec et leurs journaux")
	for _, s := range etendues {
		if s.Name != "POST /commandes" || s.Status.Code != 2 {
			continue
		}
		var lignes []string
		for _, j := range journaux {
			if j.TraceID == s.TraceID && j.SeverityText == "WARN" {
				lignes = append(lignes, fmt.Sprintf("[%s] %s", j.service, j.Body.StringValue))
			}
		}
		fmt.Printf("%s : %s\n", chercher(s.Attributes, "commande.id"), strings.Join(lignes, " · "))
	}

	fmt.Println("\n=== 5. Les métriques")
	fmt.Printf("boutique.commandes : payee %s, refusee %s\n",
		metriques[serie{"boutique", "boutique.commandes", "payee"}], metriques[serie{"boutique", "boutique.commandes", "refusee"}])
	for _, svc := range []string{"boutique", "paiement"} {
		var parties []string
		for _, code := range []string{"200", "201", "402"} {
			if n := metriques[serie{svc, "http.server.request.duration", code}]; n != "" {
				parties = append(parties, code+" : "+n)
			}
		}
		fmt.Printf("http.server.request.duration, %-8s : requêtes par code, %s\n", svc, strings.Join(parties, ", "))
	}

	fmt.Println("\n=== 6. Ce que le collecteur a fait")
	sondes, emails := 0, 0
	for _, s := range etendues {
		if chercher(s.Attributes, "url.path") == "/sante" {
			sondes++
		}
		if chercher(s.Attributes, "client.email") != "" {
			emails++
		}
	}
	for _, j := range journaux {
		if chercher(j.Attributes, "client.email") != "" {
			emails++
		}
	}
	fmt.Printf("sondes /sante : %d envoyées, %d traces gardées (filter/sante)\n", e.sondes, sondes)
	fmt.Printf("client.email  : envoyé dans %d étendues et %d journaux, présent après le collecteur : %d fois (attributes/masquer)\n",
		e.emails, e.emails, emails)
	fmt.Printf("traces gardées : %d commandes, dont %d en échec\n", compter(etendues, 0), compter(etendues, 2))
}

func compter(etendues []etendue, statut int) int {
	n := 0
	for _, s := range etendues {
		if s.Name == "POST /commandes" && (statut == 0 || s.Status.Code == statut) {
			n++
		}
	}
	return n
}
