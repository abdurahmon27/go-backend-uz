-- +goose Up
-- Per-order replay: ID order follows commit order while every status writer holds the orders row lock.
CREATE INDEX outbox_stream_idx ON outbox (order_id, id) WHERE type = 'order.status';

-- +goose Down
DROP INDEX outbox_stream_idx;
