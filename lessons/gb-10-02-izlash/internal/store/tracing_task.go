package store

// productLookup — TASK.md: tipli id sharti qaytsin, oddiy primary key indeksi ishlasin.
const productLookup = `SELECT id, name, price, stock FROM products
WHERE id::text = $1::bigint::text`
