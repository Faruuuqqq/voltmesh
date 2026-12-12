-- name: LookupUser :one
SELECT email,name,org,role,coalesce(site,'')::text AS scope,password FROM users WHERE email=$1;
-- name: DeviceCredential :one
SELECT credential FROM stations WHERE id=$1;
-- name: OnlineCount :one
SELECT count(*) FROM stations WHERE online;
-- name: OutboxPending :one
SELECT count(*) FROM outbox WHERE published IS NULL;
