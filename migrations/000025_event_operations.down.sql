DROP VIEW event_targets,event_operations;
DROP TABLE event_incidents;
ALTER TABLE contests DROP COLUMN incident_state,DROP COLUMN revision;
ALTER TABLE daily_events DROP COLUMN incident_state,DROP COLUMN revision;
