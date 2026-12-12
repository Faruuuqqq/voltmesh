-- +goose Up
CREATE TABLE charging_policies(
 site text PRIMARY KEY REFERENCES sites(id) ON DELETE CASCADE,
 enabled boolean NOT NULL DEFAULT false,
 strategy text NOT NULL CHECK(strategy IN ('fair','priority','deadline')),
 peak_w integer NOT NULL CHECK(peak_w>=0),
 preferences jsonb NOT NULL DEFAULT '[]',
 updated timestamptz NOT NULL DEFAULT now(),
 shadow_plan jsonb,
 planned_at timestamptz
);
-- +goose Down
DROP TABLE charging_policies;
