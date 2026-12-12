\set ON_ERROR_STOP on
\set closed_beta true
DO $$
BEGIN
 IF EXISTS(SELECT FROM rehearsal_prize_policy) OR EXISTS(SELECT FROM rehearsal_payouts)
 OR EXISTS(SELECT FROM rehearsal_approvals) OR EXISTS(SELECT FROM finalist_reviews) THEN
  RAISE EXCEPTION 'Closed beta requires a database without prize rehearsal data';
 END IF;
 IF (SELECT count(*) FROM pg_roles WHERE rolname IN ('iiitgsolve_api','iiitgsolve_worker','iiitgsolve_scheduler')
 AND rolcanlogin AND NOT (rolsuper OR rolcreaterole OR rolcreatedb OR rolbypassrls OR rolreplication)) <> 3 THEN
  RAISE EXCEPTION 'Provision separate restricted service logins before applying beta grants';
 END IF;
END $$;
\ir ../dev-api-grants.sql
