-- +goose Up
CREATE TABLE telemetry_samples(
 station text NOT NULL, evse integer NOT NULL, sample_at timestamptz NOT NULL,
 meter_wh bigint, power_w integer NOT NULL CHECK(power_w>=0),
 PRIMARY KEY(station,evse,sample_at), FOREIGN KEY(station,evse) REFERENCES evses
);
CREATE INDEX telemetry_samples_time ON telemetry_samples(sample_at);
-- Optional TimescaleDB on a fresh or explicitly converted database.
-- +goose StatementBegin
DO $$
BEGIN
 IF EXISTS (SELECT 1 FROM pg_available_extensions WHERE name='timescaledb') THEN
  CREATE EXTENSION IF NOT EXISTS timescaledb;
  PERFORM create_hypertable('telemetry_samples','sample_at',chunk_time_interval=>interval '1 day',if_not_exists=>true);
 END IF;
END $$;
-- +goose StatementEnd
CREATE TABLE telemetry_hourly(
 station text NOT NULL, evse integer NOT NULL, bucket timestamptz NOT NULL,
 sample_count bigint NOT NULL, sum_power_w bigint NOT NULL, min_power_w integer NOT NULL, max_power_w integer NOT NULL,
 PRIMARY KEY(station,evse,bucket), FOREIGN KEY(station,evse) REFERENCES evses
);
CREATE VIEW billing_discrepancies AS
 SELECT s.station,s.id,s.energy_wh,s.tariff,b.cost AS billed_cost,
 (s.energy_wh*s.tariff::bigint+500)/1000 AS expected_cost
 FROM sessions s LEFT JOIN billing b USING(station,id)
 WHERE (s.status='Ended' AND (b.cost IS DISTINCT FROM (s.energy_wh*s.tariff::bigint+500)/1000))
 OR (s.status<>'Ended' AND b.id IS NOT NULL);
-- +goose Down
DROP VIEW billing_discrepancies;
DROP TABLE telemetry_hourly, telemetry_samples;
