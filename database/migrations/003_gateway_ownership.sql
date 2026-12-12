-- +goose Up
ALTER TABLE stations ADD COLUMN gateway_owner text, ADD COLUMN lease_until timestamptz;
ALTER TABLE commands ADD COLUMN sent_generation bigint;
CREATE INDEX station_gateway_lease ON stations(gateway_owner, lease_until) WHERE online;
-- Existing connections must reconnect during an upgrade.
UPDATE stations SET online=false, generation=generation+1 WHERE online;
-- +goose Down
DROP INDEX station_gateway_lease;
ALTER TABLE commands DROP COLUMN sent_generation;
ALTER TABLE stations DROP COLUMN gateway_owner, DROP COLUMN lease_until;
