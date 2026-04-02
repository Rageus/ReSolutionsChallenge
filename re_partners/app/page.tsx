"use client";

import { useState } from "react";

function parsePackSizes(values: string[]): number[] {
  return values.map((s) => {
    const n = parseInt(s, 10);
    return Number.isFinite(n) && n > 0 ? n : 0;
  });
}

/** Greedy: use largest packs first to cover the item count. */
function calculatePacks(itemCount: number, sizes: number[]): { pack: number; quantity: number }[] {
  if (itemCount <= 0) return [];
  const unique = [...new Set(sizes.filter((n) => n > 0))].sort((a, b) => b - a);
  if (unique.length === 0) return [];

  let remaining = itemCount;
  const rows: { pack: number; quantity: number }[] = [];
  for (const pack of unique) {
    const quantity = Math.floor(remaining / pack);
    if (quantity > 0) {
      rows.push({ pack, quantity });
      remaining -= quantity * pack;
    }
  }
  return rows;
}

export default function Home() {
  const [packSizeInputs, setPackSizeInputs] = useState(["", "", ""]);
  const [itemsInput, setItemsInput] = useState("263");
  const [results, setResults] = useState<{ pack: number; quantity: number }[]>([]);

  function handlePackChange(index: number, value: string) {
    setPackSizeInputs((prev) => {
      const next = [...prev];
      next[index] = value;
      return next;
    });
  }

  function handleSubmitPackSizes() {
    const sizes = parsePackSizes(packSizeInputs);
    if (sizes.every((n) => n === 0)) {
      return;
    }
    // Sizes are stored in inputs; submit acknowledges configuration (hook for API later).
  }

  function handleCalculate() {
    const items = parseInt(itemsInput, 10);
    const sizes = parsePackSizes(packSizeInputs);
    if (!Number.isFinite(items) || items < 0) {
      setResults([]);
      return;
    }
    setResults(calculatePacks(items, sizes));
  }

  const displayRows =
    results.length > 0 ? results : [
      { pack: 0, quantity: 0 },
      { pack: 0, quantity: 0 },
    ];

  return (
    <div className="min-h-full bg-white text-black">
      <main className="mx-auto max-w-3xl px-4 py-10 font-sans">
        <h1 className="text-3xl font-bold tracking-tight">Order Packs Calculator</h1>

        <section className="mt-12">
          <div className="bg-neutral-200 px-3 py-2 font-bold text-neutral-900">Pack Sizes</div>
          <div className="border border-neutral-300">
            {[0, 1, 2].map((i) => (
              <div
                key={i}
                className="border-b border-neutral-200 px-3 py-3 last:border-b-0"
              >
                <input
                  type="number"
                  min={0}
                  inputMode="numeric"
                  value={packSizeInputs[i]}
                  onChange={(e) => handlePackChange(i, e.target.value)}
                  className="w-28 border-2 border-black px-2 py-1 text-base outline-none focus:ring-2 focus:ring-neutral-400"
                  aria-label={`Pack size ${i + 1}`}
                />
              </div>
            ))}
          </div>
          <button
            type="button"
            onClick={handleSubmitPackSizes}
            className="mt-4 bg-[#5cb85c] px-4 py-2 text-white hover:bg-[#4cae4c]"
          >
            Submit pack sizes change
          </button>
        </section>

        <section className="mt-14">
          <h2 className="text-2xl font-bold">Calculate packs for order</h2>
          <div className="mt-4 flex flex-wrap items-center gap-3">
            <label htmlFor="items-count" className="text-base">
              Items:
            </label>
            <input
              id="items-count"
              type="number"
              min={0}
              inputMode="numeric"
              value={itemsInput}
              onChange={(e) => setItemsInput(e.target.value)}
              className="w-28 border border-neutral-400 px-2 py-1 text-base outline-none focus:ring-2 focus:ring-neutral-400"
            />
            <button
              type="button"
              onClick={handleCalculate}
              className="bg-[#5cb85c] px-4 py-2 text-white hover:bg-[#4cae4c]"
            >
              Calculate
            </button>
          </div>

          <div className="mt-6 border border-neutral-300">
            <div className="grid grid-cols-2 border-b border-neutral-300 bg-neutral-200 font-bold">
              <div className="border-r border-neutral-300 px-3 py-2">Pack</div>
              <div className="px-3 py-2">Quantity</div>
            </div>
            {displayRows.map((row, idx) => (
              <div
                key={`${row.pack}-${row.quantity}-${idx}`}
                className="grid grid-cols-2 border-b border-neutral-300 last:border-b-0"
              >
                <div className="border-r border-neutral-300 px-3 py-3">
                  <input
                    type="text"
                    readOnly
                    value={row.pack > 0 ? String(row.pack) : ""}
                    className="w-full border-2 border-black px-2 py-1 text-base bg-white"
                    tabIndex={-1}
                    aria-label={`Result pack ${idx + 1}`}
                  />
                </div>
                <div className="px-3 py-3">
                  <input
                    type="text"
                    readOnly
                    value={row.quantity > 0 ? String(row.quantity) : ""}
                    className="w-full border-2 border-black px-2 py-1 text-base bg-white"
                    tabIndex={-1}
                    aria-label={`Result quantity ${idx + 1}`}
                  />
                </div>
              </div>
            ))}
          </div>
        </section>
      </main>
    </div>
  );
}
