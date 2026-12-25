-- +goose Up
CREATE INDEX order_history_lookup ON pressdesk.order_status_history(order_id,created,id);
CREATE INDEX appearance_history_lookup ON pressdesk.ad_issue_history(appearance_id,created,id);

-- +goose Down
DROP INDEX pressdesk.appearance_history_lookup;
DROP INDEX pressdesk.order_history_lookup;
