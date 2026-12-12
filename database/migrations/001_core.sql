-- +goose Up
CREATE EXTENSION IF NOT EXISTS btree_gist;
CREATE TABLE organizations(id text PRIMARY KEY, name text NOT NULL);
CREATE TABLE sites(id text PRIMARY KEY, org text NOT NULL REFERENCES organizations, name text NOT NULL, city text NOT NULL,
 capacity_w integer NOT NULL CHECK(capacity_w BETWEEN 1000 AND 100000000), tariff integer NOT NULL CHECK(tariff BETWEEN 1 AND 1000000));
CREATE TABLE users(email text PRIMARY KEY, name text NOT NULL, org text NOT NULL REFERENCES organizations, role text NOT NULL, site text REFERENCES sites, password bytea NOT NULL);
CREATE TABLE stations(id text PRIMARY KEY, site text NOT NULL REFERENCES sites, serial text NOT NULL UNIQUE, vendor text NOT NULL, model text NOT NULL, firmware text NOT NULL DEFAULT '1.0.0', credential bytea NOT NULL,
 online boolean NOT NULL DEFAULT false, last_seen timestamptz, generation bigint NOT NULL DEFAULT 0, disconnected timestamptz, drops int DEFAULT 0);
CREATE INDEX stations_site ON stations(site);
CREATE TABLE evses(station text REFERENCES stations, evse int CHECK(evse>0), max_w int NOT NULL CHECK(max_w>0), applied_w int, power_w int DEFAULT 0, meter_wh bigint DEFAULT 0, sample_at timestamptz, PRIMARY KEY(station,evse));
CREATE TABLE connectors(station text, evse int, connector int, kind text NOT NULL, status text NOT NULL DEFAULT 'Unavailable', updated timestamptz,
 PRIMARY KEY(station,evse,connector), FOREIGN KEY(station,evse) REFERENCES evses);
CREATE TABLE sessions(station text, id text, evse int NOT NULL, status text NOT NULL, started timestamptz, ended timestamptz, first_wh bigint, last_wh bigint,
 energy_wh bigint NOT NULL DEFAULT 0, tariff integer NOT NULL, last_seq int DEFAULT -1, reason text, driver text,
 PRIMARY KEY(station,id), FOREIGN KEY(station,evse) REFERENCES evses);
CREATE UNIQUE INDEX one_active ON sessions(station,evse) WHERE status IN ('Charging','Suspended','Started');
CREATE INDEX sessions_by_time ON sessions(started DESC);
CREATE TABLE transaction_events(station text, id text, seq int CHECK (seq>=0), kind text NOT NULL, occurred timestamptz NOT NULL, meter bigint, watts int, digest bytea NOT NULL,
 PRIMARY KEY(station,id,seq), FOREIGN KEY(station,id) REFERENCES sessions);
CREATE TABLE billing(station text,id text, cost bigint CHECK(cost>=0), issued timestamptz DEFAULT now(), PRIMARY KEY(station,id), FOREIGN KEY(station,id) REFERENCES sessions);
CREATE TABLE hourly(station text REFERENCES stations, bucket timestamptz, wh bigint NOT NULL, PRIMARY KEY(station,bucket));
CREATE INDEX hourly_by_time ON hourly(bucket);
CREATE TABLE reservations(id serial PRIMARY KEY, station text, evse int, starts timestamptz NOT NULL, ends timestamptz NOT NULL, status text NOT NULL, owner_email text NOT NULL REFERENCES users, idem text NOT NULL,
 UNIQUE(owner_email,idem), FOREIGN KEY(station,evse) REFERENCES evses, CHECK (ends>starts),
 EXCLUDE USING gist(station WITH =,evse WITH =,tstzrange(starts,ends,'[)') WITH &&) WHERE (status IN ('Scheduled','Pending','Confirmed','Cancelling')));
CREATE TABLE commands(id text PRIMARY KEY, station text NOT NULL REFERENCES stations, evse int NOT NULL, action text NOT NULL, payload jsonb NOT NULL, response jsonb, status text NOT NULL DEFAULT 'Queued', reservation int REFERENCES reservations, created timestamptz NOT NULL DEFAULT now(), expires timestamptz NOT NULL DEFAULT now()+interval '12 seconds');
CREATE INDEX pending_commands ON commands(created) WHERE status IN ('Queued','Sent');
CREATE TABLE incidents(id bigserial PRIMARY KEY, station text REFERENCES stations, evse int NOT NULL DEFAULT 0, kind text NOT NULL, status text DEFAULT 'Open', detail text, hits integer NOT NULL DEFAULT 1, created timestamptz DEFAULT now(), updated timestamptz DEFAULT now());
CREATE UNIQUE INDEX incident_dedupe ON incidents(station,evse,kind) WHERE status!='Resolved';
CREATE TABLE incident_actions(id bigserial PRIMARY KEY, incident bigint REFERENCES incidents, actor text, status text, note text, at timestamptz DEFAULT now());
CREATE TABLE audit(id bigserial PRIMARY KEY, org text NOT NULL, site text, actor text NOT NULL, action text NOT NULL, target text NOT NULL, at timestamptz DEFAULT now());
CREATE TABLE inbox(id bigserial PRIMARY KEY, station text REFERENCES stations, correlation text NOT NULL, action text NOT NULL, payload jsonb NOT NULL, at timestamptz DEFAULT now(), UNIQUE(station,correlation));
CREATE INDEX inbox_latest ON inbox(station,id DESC);
CREATE TABLE outbox(id bigserial PRIMARY KEY, topic text NOT NULL, key text NOT NULL, payload jsonb NOT NULL, created timestamptz DEFAULT now(), published timestamptz);
CREATE INDEX unpublished ON outbox(id) WHERE published IS NULL;
CREATE TABLE processed_events(id bigint PRIMARY KEY, at timestamptz DEFAULT now());
CREATE TABLE topic_counts(topic text PRIMARY KEY, total bigint NOT NULL);
-- +goose Down
DROP TABLE topic_counts,processed_events,outbox,inbox,audit,incident_actions,incidents,commands,reservations,hourly,billing,transaction_events,sessions,connectors,evses,stations,users,sites,organizations;
