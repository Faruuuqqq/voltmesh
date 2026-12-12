-- +goose Up
ALTER TABLE charging_policies ADD COLUMN auto_dispatch boolean NOT NULL DEFAULT false, ADD COLUMN dispatch_state text NOT NULL DEFAULT 'Shadow';
ALTER TABLE commands ADD COLUMN auto_profile boolean NOT NULL DEFAULT false;
ALTER TABLE evses ADD COLUMN applied_generation bigint;
-- +goose Down
ALTER TABLE evses DROP COLUMN applied_generation;
ALTER TABLE commands DROP COLUMN auto_profile;
ALTER TABLE charging_policies DROP COLUMN auto_dispatch,DROP COLUMN dispatch_state;
