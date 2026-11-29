// Démonstration du chapitre III.7 : observer un système avec OpenTelemetry.
//
// Deux services, boutique et paiement, sont instrumentés avec le SDK
// OpenTelemetry : traces (otelhttp et étendues manuelles), journaux (slog
// relié par otelslog) et métriques. Ils envoient tout en OTLP au collecteur,
// qui filtre, masque et écrit dans des fichiers. Le programme passe vingt
// commandes, dont quatre refusées, interroge trois fois la sonde de santé,
// puis relit ce que le collecteur a écrit (lecture.go).
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"sync"
	"time"

	"go.opentelemetry.io/contrib/bridges/otelslog"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/exporters/otlp/otlplog/otlploggrpc"
	"go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetricgrpc"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"
	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/propagation"
	sdklog "go.opentelemetry.io/otel/sdk/log"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/trace"
)

// service regroupe ce qu'OpenTelemetry fournit à un service : un fournisseur
// par signal, tous marqués de son nom (service.name).
type service struct {
	tp     *sdktrace.TracerProvider
	mp     *sdkmetric.MeterProvider
	lp     *sdklog.LoggerProvider
	tracer trace.Tracer
	meter  metric.Meter
	log    *slog.Logger
}

func nouveauService(ctx context.Context, nom, adresse string) *service {
	res := resource.NewSchemaless(attribute.String("service.name", nom))
	te, err := otlptracegrpc.New(ctx, otlptracegrpc.WithInsecure(), otlptracegrpc.WithEndpoint(adresse))
	verifier(err)
	me, err := otlpmetricgrpc.New(ctx, otlpmetricgrpc.WithInsecure(), otlpmetricgrpc.WithEndpoint(adresse))
	verifier(err)
	le, err := otlploggrpc.New(ctx, otlploggrpc.WithInsecure(), otlploggrpc.WithEndpoint(adresse))
	verifier(err)
	s := &service{
		tp: sdktrace.NewTracerProvider(sdktrace.WithBatcher(te), sdktrace.WithResource(res)),
		mp: sdkmetric.NewMeterProvider(sdkmetric.WithReader(sdkmetric.NewPeriodicReader(me)), sdkmetric.WithResource(res)),
		lp: sdklog.NewLoggerProvider(sdklog.WithProcessor(sdklog.NewBatchProcessor(le)), sdklog.WithResource(res)),
	}
	s.tracer = s.tp.Tracer(nom)
	s.meter = s.mp.Meter(nom)
	// slog écrit dans OpenTelemetry : chaque enregistrement porte le trace_id
	// et le span_id du contexte passé à InfoContext, WarnContext…
	s.log = otelslog.NewLogger(nom, otelslog.WithLoggerProvider(s.lp))
	return s
}

// arreter vide les tampons : ce qui n'est pas envoyé est perdu.
func (s *service) arreter(ctx context.Context) {
	verifier(s.tp.Shutdown(ctx))
	verifier(s.mp.Shutdown(ctx))
	verifier(s.lp.Shutdown(ctx))
}

func (s *service) gestionnaire(mux http.Handler) http.Handler {
	return otelhttp.NewHandler(mux, "",
		otelhttp.WithTracerProvider(s.tp), otelhttp.WithMeterProvider(s.mp),
		otelhttp.WithSpanNameFormatter(func(_ string, r *http.Request) string { return r.Method + " " + r.URL.Path }))
}

type demande struct {
	Commande, Email, Carte string
}

// --- Le service paiement ----------------------------------------------------

var (
	premierTraceparent string
	unSeul             sync.Once
)

func paiement(s *service) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /paiements", func(w http.ResponseWriter, r *http.Request) {
		unSeul.Do(func() { premierTraceparent = r.Header.Get("traceparent") })
		var d demande
		verifier(json.NewDecoder(r.Body).Decode(&d))
		ctx, span := s.tracer.Start(r.Context(), "débiter la carte",
			trace.WithAttributes(attribute.String("commande.id", d.Commande)))
		defer span.End()
		time.Sleep(20 * time.Millisecond) // l'appel à la banque
		if d.Carte == "refusée" {
			span.SetStatus(codes.Error, "carte refusée")
			s.log.WarnContext(ctx, "carte refusée", "commande.id", d.Commande)
			w.WriteHeader(http.StatusPaymentRequired)
			return
		}
		s.log.InfoContext(ctx, "carte débitée", "commande.id", d.Commande)
		w.WriteHeader(http.StatusCreated)
	})
	return s.gestionnaire(mux)
}

// --- Le service boutique ----------------------------------------------------

func boutique(s *service, urlPaiement string) http.Handler {
	// Le client HTTP instrumenté crée une étendue par appel, et ajoute l'en-tête
	// traceparent : le service paiement continue la même trace.
	client := &http.Client{Transport: otelhttp.NewTransport(http.DefaultTransport,
		otelhttp.WithTracerProvider(s.tp), otelhttp.WithMeterProvider(s.mp),
		otelhttp.WithSpanNameFormatter(func(_ string, r *http.Request) string { return "appel " + r.Method + " " + r.URL.Path }))}
	commandes, err := s.meter.Int64Counter("boutique.commandes",
		metric.WithDescription("Commandes passées, par résultat"))
	verifier(err)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /sante", func(w http.ResponseWriter, r *http.Request) {})
	mux.HandleFunc("POST /commandes", func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		var d demande
		verifier(json.NewDecoder(r.Body).Decode(&d))
		serveur := trace.SpanFromContext(ctx)
		serveur.SetAttributes(attribute.String("commande.id", d.Commande), attribute.String("client.email", d.Email))
		s.log.InfoContext(ctx, "commande reçue", "commande.id", d.Commande, "client.email", d.Email)

		_, panier := s.tracer.Start(ctx, "lire le panier")
		time.Sleep(5 * time.Millisecond)
		panier.End()

		corps, _ := json.Marshal(d)
		req, _ := http.NewRequestWithContext(ctx, "POST", urlPaiement+"/paiements", bytes.NewReader(corps))
		rep, err := client.Do(req)
		verifier(err)
		rep.Body.Close()
		if rep.StatusCode != http.StatusCreated {
			serveur.SetStatus(codes.Error, "paiement refusé")
			s.log.WarnContext(ctx, "paiement refusé", "commande.id", d.Commande)
			commandes.Add(ctx, 1, metric.WithAttributes(attribute.String("resultat", "refusee")))
			w.WriteHeader(http.StatusPaymentRequired)
			return
		}
		commandes.Add(ctx, 1, metric.WithAttributes(attribute.String("resultat", "payee")))
		w.WriteHeader(http.StatusCreated)
	})
	return s.gestionnaire(mux)
}

func verifier(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

func main() {
	ctx := context.Background()
	adresse, sortie := os.Getenv("OTLP_ADRESSE"), os.Getenv("SORTIE")
	otel.SetTextMapPropagator(propagation.TraceContext{})

	sBoutique, sPaiement := nouveauService(ctx, "boutique", adresse), nouveauService(ctx, "paiement", adresse)
	srvPaiement := httptest.NewServer(paiement(sPaiement))
	srvBoutique := httptest.NewServer(boutique(sBoutique, srvPaiement.URL))

	for i := 1; i <= 20; i++ {
		carte := "valide"
		if i%5 == 0 {
			carte = "refusée"
		}
		corps, _ := json.Marshal(demande{Commande: fmt.Sprintf("c%02d", i), Email: fmt.Sprintf("client%02d@exemple.fr", i), Carte: carte})
		rep, err := http.Post(srvBoutique.URL+"/commandes", "application/json", bytes.NewReader(corps))
		verifier(err)
		rep.Body.Close()
	}
	for range 3 {
		rep, err := http.Get(srvBoutique.URL + "/sante")
		verifier(err)
		rep.Body.Close()
	}
	srvBoutique.Close()
	srvPaiement.Close()
	sBoutique.arreter(ctx)
	sPaiement.arreter(ctx)

	envoye := envoi{commandes: 20, refusees: 4, sondes: 3, emails: 20, traceparent: premierTraceparent}
	time.Sleep(3 * time.Second) // le temps que le collecteur regroupe et écrive
	analyser(sortie, envoye)
}
