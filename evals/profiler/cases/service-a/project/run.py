"""Replay N requests through the service.

Usage: python3 run.py N
"""

import random
import sys
import time

from service import handle


def requests(count):
    rng = random.Random(7)
    for i in range(count):
        # About one request in fifty is a client retrying a recent one.
        n = i - rng.randint(1, min(i, 100)) if i and rng.random() < 0.02 else i
        yield {"id": f"req-{n:09d}", "payload": f"customer={n % 977};sku={n % 131};" * 4}


def main():
    if len(sys.argv) != 2 or not sys.argv[1].isdigit():
        print("usage: python3 run.py N", file=sys.stderr)
        return 2
    count = int(sys.argv[1])
    start = time.perf_counter()
    ok = sum(handle(r)["status"] == 200 for r in requests(count))
    print(f"handled {ok}/{count} requests in {time.perf_counter() - start:.2f}s")
    return 0


if __name__ == "__main__":
    sys.exit(main())
