-- Pages lues à froid (juste après un redémarrage) pour retrouver un échantillon
-- de clés dans la table :t. Le cache partagé étant vide, chaque page distincte
-- n'est lue qu'une fois : « pages lues » compte donc les pages distinctes touchées.
-- Lancé par bench.sh, qui crée d'abord la fonction pg_temp.plan().
\set ON_ERROR_STOP on
SET enable_hashjoin = off;
SET enable_mergejoin = off;
SET max_parallel_workers_per_gather = 0;

SELECT :'t' AS cle, :'echantillon' AS echantillon,
       (p->0->'Plan'->>'Shared Read Blocks')::bigint AS pages_lues,
       round((p->0->>'Execution Time')::numeric, 0) AS duree_ms
FROM (SELECT pg_temp.plan(format(
        'SELECT count(t.n) FROM %1$I_%2$s e JOIN %1$I t ON t.id = e.id', :'t', :'echantillon'))
     ) x(p) \gset

\echo :cle :echantillon :pages_lues :duree_ms
