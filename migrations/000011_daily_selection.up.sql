BEGIN;
ALTER TABLE problem_versions ADD CONSTRAINT version_draft_division UNIQUE(id,draft_id,division);
CREATE TABLE daily_reserves (
 draft_id uuid PRIMARY KEY, version_id uuid NOT NULL REFERENCES problem_approvals(version_id),
 division text NOT NULL, designated_by uuid NOT NULL REFERENCES users, designated_at timestamptz NOT NULL DEFAULT now(),
 FOREIGN KEY(version_id,draft_id,division) REFERENCES problem_versions(id,draft_id,division)
);
CREATE TABLE daily_assignments (
 event_id uuid PRIMARY KEY, division text NOT NULL, draft_id uuid NOT NULL UNIQUE,
 version_id uuid NOT NULL REFERENCES problem_approvals(version_id),
 method text NOT NULL CHECK(method IN ('weighted_random','approved_reserve')),
 algorithm text NOT NULL, candidate_count integer NOT NULL CHECK(candidate_count>0),
 selected_at timestamptz NOT NULL DEFAULT clock_timestamp(), actor_id uuid REFERENCES users,
 CHECK((method='approved_reserve')=(actor_id IS NOT NULL)),
 FOREIGN KEY(event_id,division) REFERENCES daily_events(id,division),
 FOREIGN KEY(version_id,draft_id,division) REFERENCES problem_versions(id,draft_id,division)
);

-- Both automatic draws and manual reserves use the same policy and exposure filters.
CREATE FUNCTION daily_candidates(slot uuid, emergency boolean)
RETURNS TABLE(version_id uuid,draft_id uuid,division text,weight double precision)
LANGUAGE sql STABLE AS $$
 WITH pool AS (
  SELECT p.id,p.draft_id,p.division,p.difficulty,p.topics FROM approved_problem_pool p
  WHERE NOT emergency AND NOT EXISTS(SELECT FROM daily_reserves r WHERE r.draft_id=p.draft_id)
  UNION ALL
  SELECT p.id,p.draft_id,p.division,p.difficulty,p.topics FROM daily_reserves r
  JOIN problem_versions p ON p.id=r.version_id WHERE emergency
 ), eligible AS (
  SELECT v.*,e.local_date,
   CASE v.difficulty WHEN 'easy' THEN policy.easy_weight WHEN 'medium' THEN policy.medium_weight
    WHEN 'hard' THEN policy.hard_weight ELSE 0 END AS base
  FROM daily_events e JOIN daily_policies policy ON policy.id=e.policy_id JOIN pool v ON v.division=e.division
  WHERE e.id=slot AND (cardinality(policy.allowed_topics)=0 OR v.topics <@ policy.allowed_topics)
  AND NOT EXISTS(SELECT FROM daily_assignments used WHERE used.draft_id=v.draft_id)
 )
 SELECT v.id,v.draft_id,v.division,v.base::double precision/(1+(
   SELECT count(*) FROM daily_assignments prev JOIN daily_events e ON e.id=prev.event_id
   JOIN problem_versions p ON p.id=prev.version_id
   WHERE e.division=v.division AND e.local_date BETWEEN v.local_date-7 AND v.local_date-1
   AND p.topics && v.topics))
 FROM eligible v WHERE v.base>0
$$;
COMMIT;
