-- +goose Up
CREATE TABLE pressdesk.order_requests (
 request_id uuid PRIMARY KEY,
 order_id uuid UNIQUE NOT NULL REFERENCES pressdesk.orders,
 digest bytea NOT NULL CHECK(octet_length(digest)=32),
 ad_ids uuid[] NOT NULL CHECK(cardinality(ad_ids) BETWEEN 1 AND 50)
);
