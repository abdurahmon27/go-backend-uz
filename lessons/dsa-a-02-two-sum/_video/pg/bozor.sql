-- Jadvallar GB-5 migratsiyalari bilan bir xil. Maʼlumot esa bozor'niki emas: DSA laboratoriyasi uchun
-- kengaytirilgan sinov maʼlumoti (1000 mahsulot, 2000 buyurtma, 10000 buyurtma qatori), rejani koʻrish uchun.
CREATE TABLE products (
    id     bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name   text    NOT NULL UNIQUE CHECK (name <> ''),
    price  bigint  NOT NULL CHECK (price > 0),
    stock  integer NOT NULL DEFAULT 0 CHECK (stock >= 0),
    active boolean NOT NULL DEFAULT true
);
CREATE TABLE orders (
    id       bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    customer text   NOT NULL,
    note     text,
    status   text   NOT NULL DEFAULT 'yangi' CHECK (status <> '')
);
CREATE TABLE order_items (
    id         bigint  GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    order_id   bigint  NOT NULL REFERENCES orders (id),
    product_id bigint  NOT NULL REFERENCES products (id),
    quantity   integer NOT NULL CHECK (quantity > 0),
    unit_price bigint  NOT NULL CHECK (unit_price > 0)
);
INSERT INTO products (name, price, stock)
SELECT 'mahsulot-' || g, 100000 + 500 * g, 50 FROM generate_series(1, 1000) g;
INSERT INTO orders (customer) SELECT 'xaridor-' || g FROM generate_series(1, 2000) g;
INSERT INTO order_items (order_id, product_id, quantity, unit_price)
SELECT 1 + (g % 2000), 1 + (g * 7 % 1000), 1 + g % 3, 100000 FROM generate_series(1, 10000) g;
ANALYZE;
