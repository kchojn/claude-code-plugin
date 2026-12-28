// Writes data/catalog.json, a product catalog of about 2 MB.
import { mkdirSync, writeFileSync } from "node:fs";

const dir = new URL("./data/", import.meta.url);
mkdirSync(dir, { recursive: true });

const products = Array.from({ length: 10000 }, (_, i) => ({
  sku: `SKU-${i}`,
  name: `Product number ${i} in the standard range, boxed and labelled for retail sale, supplied in cartons of twelve units`,
  cents: 100 + ((i * 7919) % 90000),
  tags: ["retail", "stocked", `aisle-${i % 40}`],
}));

writeFileSync(new URL("catalog.json", dir), JSON.stringify(products));
