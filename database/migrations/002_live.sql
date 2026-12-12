-- +goose Up
CREATE INDEX active_session ON sessions(station,evse,started DESC) WHERE ended IS NULL AND status!='Ended';
CREATE INDEX latest_bill ON billing(issued DESC);
CREATE INDEX incident_date ON incidents(updated DESC);
CREATE INDEX event_filter ON inbox(action,id DESC);
CREATE INDEX active_bookings ON reservations(starts) WHERE status='Scheduled';
-- +goose Down
DROP INDEX active_session, latest_bill, incident_date, event_filter, active_bookings;
