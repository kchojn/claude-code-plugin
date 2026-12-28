import { readFileSync } from "node:fs";
import { createServer } from "node:http";

const PORT = Number(process.env.PORT ?? 3000);
const CATALOG = new URL("./data/catalog.json", import.meta.url);

type Product = { sku: string; name: string; cents: number; tags: string[] };

// Read the current catalog so that price updates apply without a restart.
function loadCatalog(): Product[] {
  return JSON.parse(readFileSync(CATALOG, "utf8"));
}

const server = createServer((req, res) => {
  const url = new URL(req.url ?? "/", "http://localhost");
  if (url.pathname !== "/price") {
    res.writeHead(404).end();
    return;
  }
  const sku = url.searchParams.get("sku");
  const product = loadCatalog().find((p) => p.sku === sku);
  if (!product) {
    res.writeHead(404).end();
    return;
  }
  res.writeHead(200, { "content-type": "application/json" });
  res.end(JSON.stringify({ sku: product.sku, cents: product.cents }));
});

server.listen(PORT, "127.0.0.1", () => console.log(`listening on ${PORT}`));
