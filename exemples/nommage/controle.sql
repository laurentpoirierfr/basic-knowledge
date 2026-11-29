-- Contrôle des noms d'une base PostgreSQL (annexe B.5) : psql -f controle.sql
-- Ne doit rien renvoyer. Sur PostgreSQL 18, les contraintes NOT NULL sont nommées <table>_<colonne>_not_null.

-- Tables et colonnes qui ne sont pas en snake_case
SELECT c.relname AS table, a.attname AS colonne
FROM pg_class c
JOIN pg_namespace n ON n.oid = c.relnamespace
LEFT JOIN pg_attribute a ON a.attrelid = c.oid AND a.attnum > 0 AND NOT a.attisdropped
                         AND a.attname !~ '^[a-z][a-z0-9]*(_[a-z0-9]+)*$'
WHERE n.nspname = 'public' AND c.relkind IN ('r', 'p', 'v', 'm')
  AND (c.relname !~ '^[a-z][a-z0-9]*(_[a-z0-9]+)*$' OR a.attname IS NOT NULL)
ORDER BY 1, 2;

-- Index et contraintes sans l'un des suffixes de PostgreSQL
SELECT c.relname AS nom, 'index' AS sorte
FROM pg_class c JOIN pg_namespace n ON n.oid = c.relnamespace
WHERE n.nspname = 'public' AND c.relkind = 'i' AND c.relname !~ '_(pkey|key|idx|excl)$'
UNION ALL
SELECT c.conname, 'contrainte'
FROM pg_constraint c JOIN pg_namespace n ON n.oid = c.connamespace
WHERE n.nspname = 'public' AND c.conname !~ '_(pkey|fkey|key|check|excl|not_null)$'
ORDER BY 1;
