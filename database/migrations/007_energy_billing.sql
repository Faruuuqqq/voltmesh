-- +goose Up
ALTER TABLE charging_policies DROP CONSTRAINT charging_policies_strategy_check;
ALTER TABLE charging_policies ADD CONSTRAINT charging_policies_strategy_check CHECK(strategy IN ('fair','priority','deadline','energy'));
CREATE TABLE energy_targets(
 station text NOT NULL,id text NOT NULL,target_wh bigint NOT NULL CHECK(target_wh BETWEEN 1 AND 1000000000),
 deadline timestamptz NOT NULL,updated timestamptz NOT NULL DEFAULT now(),
 PRIMARY KEY(station,id),FOREIGN KEY(station,id) REFERENCES sessions(station,id) ON DELETE CASCADE
);
CREATE TABLE billing_adjustments(
 station text NOT NULL,id text NOT NULL,delta bigint NOT NULL,reason text NOT NULL,
 actor text NOT NULL,created timestamptz NOT NULL DEFAULT now(),request_id text NOT NULL,
 PRIMARY KEY(station,id,request_id),FOREIGN KEY(station,id) REFERENCES sessions(station,id) ON DELETE CASCADE
);
CREATE OR REPLACE VIEW billing_discrepancies AS
 SELECT s.station,s.id,s.energy_wh,s.tariff,b.cost AS billed_cost,
 (s.energy_wh*s.tariff::bigint+500)/1000 AS expected_cost,
 coalesce(a.adjustment,0)::bigint AS adjustment,
 coalesce(b.cost,0)+coalesce(a.adjustment,0)::bigint AS effective_cost
 FROM sessions s LEFT JOIN billing b USING(station,id)
 LEFT JOIN LATERAL(SELECT sum(delta) adjustment FROM billing_adjustments a WHERE a.station=s.station AND a.id=s.id)a ON true
 WHERE (s.status='Ended' AND (coalesce(b.cost,0)+coalesce(a.adjustment,0)<>(s.energy_wh*s.tariff::bigint+500)/1000 OR (b.id IS NULL AND a.adjustment IS NULL)))
 OR (s.status<>'Ended' AND b.id IS NOT NULL);
-- +goose Down
DROP VIEW billing_discrepancies;
CREATE VIEW billing_discrepancies AS
 SELECT s.station,s.id,s.energy_wh,s.tariff,b.cost AS billed_cost,
 (s.energy_wh*s.tariff::bigint+500)/1000 AS expected_cost
 FROM sessions s LEFT JOIN billing b USING(station,id)
 WHERE (s.status='Ended' AND (b.cost IS DISTINCT FROM (s.energy_wh*s.tariff::bigint+500)/1000))
 OR (s.status<>'Ended' AND b.id IS NOT NULL);
DROP TABLE billing_adjustments,energy_targets;
UPDATE charging_policies SET strategy='fair',enabled=false WHERE strategy='energy';
ALTER TABLE charging_policies DROP CONSTRAINT charging_policies_strategy_check;
ALTER TABLE charging_policies ADD CONSTRAINT charging_policies_strategy_check CHECK(strategy IN ('fair','priority','deadline'));
