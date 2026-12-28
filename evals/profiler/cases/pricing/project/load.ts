// Sends concurrent price requests and prints latency percentiles.
import { Agent, get } from "node:http";

const PORT = Number(process.env.PORT ?? 3000);
const TOTAL = Number(process.argv[2] ?? 500);
const CONCURRENCY = Number(process.argv[3] ?? 50);

const agent = new Agent({ keepAlive: true, maxSockets: CONCURRENCY });

function request(sku: string): Promise<number> {
  const start = performance.now();
  return new Promise((resolve, reject) => {
    get({ host: "127.0.0.1", port: PORT, path: `/price?sku=${sku}`, agent }, (res) => {
      res.resume();
      res.on("end", () => {
        if (res.statusCode !== 200) reject(new Error(`status ${res.statusCode}`));
        else resolve(performance.now() - start);
      });
    }).on("error", reject);
  });
}

const latencies: number[] = [];
let next = 0;
const started = performance.now();

async function worker(): Promise<void> {
  while (next < TOTAL) {
    const i = next++;
    latencies.push(await request(`SKU-${(i * 7919) % 10000}`));
  }
}

await Promise.all(Array.from({ length: CONCURRENCY }, worker));
const seconds = (performance.now() - started) / 1000;
agent.destroy();

latencies.sort((a, b) => a - b);
const pct = (p: number) => latencies[Math.min(latencies.length - 1, Math.floor((p / 100) * latencies.length))].toFixed(1);
console.log(`requests=${latencies.length} concurrency=${CONCURRENCY} rps=${(latencies.length / seconds).toFixed(0)}`);
console.log(`latency ms p50=${pct(50)} p95=${pct(95)} p99=${pct(99)}`);
