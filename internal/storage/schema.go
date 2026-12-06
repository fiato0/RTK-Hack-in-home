package storage

// Schema is the Postgres shape for a future driver.
// Nothing in the running server executes these statements.
const Schema = `
CREATE TABLE dataset (
    id boolean PRIMARY KEY DEFAULT true CHECK (id),
    stock jsonb NOT NULL,
    stock_order text[] NOT NULL,
    loaded boolean NOT NULL
);

CREATE TABLE request (
    id text PRIMARY KEY,
    priority integer NOT NULL,
    status text NOT NULL,
    warehouse text NOT NULL DEFAULT '',
    items jsonb NOT NULL,
    item_order text[] NOT NULL,
    deficit jsonb NOT NULL
);

CREATE TABLE warehouse_stock (
    warehouse text NOT NULL,
    material text NOT NULL,
    total integer NOT NULL CHECK (total >= 0),
    PRIMARY KEY (warehouse, material)
);

CREATE TABLE reservation_source (
    request_id text NOT NULL REFERENCES request (id),
    source_warehouse text NOT NULL,
    material text NOT NULL,
    quantity integer NOT NULL CHECK (quantity > 0),
    PRIMARY KEY (request_id, source_warehouse, material)
);

CREATE TABLE operation (
    seq bigserial PRIMARY KEY,
    at timestamptz NOT NULL,
    kind text NOT NULL,
    request_id text NOT NULL DEFAULT '',
    result text NOT NULL
);
`
