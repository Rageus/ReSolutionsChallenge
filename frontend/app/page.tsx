"use client";

import { useCallback, useEffect, useState } from "react";

const apiBase = process.env.NEXT_PUBLIC_API_BASE_URL ?? "";
const apiTargetName = (process.env.NEXT_PUBLIC_API_TARGET_NAME ?? "").trim();

const btnPrimary =
  "bg-[#5cb85c] px-4 py-2 text-white hover:bg-[#4cae4c] disabled:opacity-60 disabled:pointer-events-none";

const btnSecondary =
  "border border-neutral-400 bg-white px-3 py-1.5 text-sm text-neutral-800 hover:bg-neutral-50 disabled:opacity-60 disabled:pointer-events-none";

const btnDanger =
  "border border-red-300 bg-white px-3 py-1.5 text-sm text-red-800 hover:bg-red-50 disabled:opacity-60 disabled:pointer-events-none";

const maxPackSizes = 100;

type PackRow = { pack: number; quantity: number };

export default function Home() {
  const [packValues, setPackValues] = useState<number[]>([]);
  const [packsReady, setPacksReady] = useState(false);
  const [packsLoadError, setPacksLoadError] = useState<string | null>(null);
  const [packsSaveError, setPacksSaveError] = useState<string | null>(null);
  const [packsSavePending, setPacksSavePending] = useState(false);

  const [displayRows, setDisplayRows] = useState<PackRow[]>([]);
  const [calculateError, setCalculateError] = useState<string | null>(null);
  const [calculatePending, setCalculatePending] = useState(false);
  const [itemsOrdered, setItemsOrdered] = useState("263");

  const loadPacks = useCallback(async () => {
    setPacksLoadError(null);
    setPacksReady(false);
    try {
      const res = await fetch(`${apiBase}/getPacks`);
      if (!res.ok) {
        setPacksLoadError(`Could not load pack sizes (${res.status})`);
        setPacksReady(true);
        return;
      }
      const data = (await res.json()) as { packValues?: unknown };
      const raw = data.packValues;
      if (!Array.isArray(raw)) {
        setPacksLoadError("Invalid pack sizes response");
        setPacksReady(true);
        return;
      }
      const nums = raw
        .map((v) => (typeof v === "number" ? v : Number.parseInt(String(v), 10)))
        .filter((n) => Number.isFinite(n) && n >= 1);
      setPackValues(nums);
      setPacksReady(true);
    } catch (e) {
      setPacksLoadError(e instanceof Error ? e.message : "Could not load pack sizes");
      setPacksReady(true);
    }
  }, []);

  useEffect(() => {
    void loadPacks();
  }, [loadPacks]);

  async function handleSubmitPackSizes() {
    setPacksSaveError(null);
    setPacksSavePending(true);
    try {
      const res = await fetch(`${apiBase}/changePacks`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ packValues }),
      });
      const text = await res.text();
      if (!res.ok) {
        setPacksSaveError(text || `Save failed (${res.status})`);
        return;
      }
      let data: { packValues?: number[] };
      try {
        data = JSON.parse(text) as { packValues?: number[] };
      } catch {
        setPacksSaveError("Invalid response from server");
        return;
      }
      if (Array.isArray(data.packValues)) {
        setPackValues(data.packValues);
      }
    } catch (e) {
      setPacksSaveError(e instanceof Error ? e.message : "Save failed");
    } finally {
      setPacksSavePending(false);
    }
  }

  function updatePackAt(index: number, raw: string) {
    const n = Number.parseInt(raw, 10);
    setPackValues((prev) => {
      const next = [...prev];
      next[index] = Number.isFinite(n) && n >= 1 ? n : 0;
      return next;
    });
  }

  function addPackSize() {
    setPackValues((prev) => {
      if (prev.length >= maxPackSizes) return prev;
      const valid = prev.filter((n) => Number.isFinite(n) && n >= 1);
      const highest = valid.length > 0 ? Math.max(...valid) : 0;
      return [...prev, highest + 1];
    });
  }

  function removePackAt(index: number) {
    setPackValues((prev) => prev.filter((_, i) => i !== index));
  }

  async function handleCalculate() {
    setCalculateError(null);
    const items = Number.parseInt(itemsOrdered, 10);
    if (!Number.isFinite(items) || items < 1) {
      setCalculateError("Enter a whole number of items (at least 1).");
      return;
    }

    setCalculatePending(true);
    try {
      const res = await fetch(`${apiBase}/calculatePacks`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ itemsOrdered: items }),
      });
      const text = await res.text();
      if (!res.ok) {
        setCalculateError(text || `Request failed (${res.status})`);
        setDisplayRows([]);
        return;
      }
      let data: { packsSorted?: PackRow[] };
      try {
        data = JSON.parse(text) as { packsSorted?: PackRow[] };
      } catch {
        setCalculateError("Invalid response from server");
        setDisplayRows([]);
        return;
      }
      setDisplayRows(Array.isArray(data.packsSorted) ? data.packsSorted : []);
    } catch (e) {
      setCalculateError(e instanceof Error ? e.message : "Request failed");
      setDisplayRows([]);
    } finally {
      setCalculatePending(false);
    }
  }

  const canSavePacks =
    packValues.length > 0 && packValues.every((n) => Number.isFinite(n) && n >= 1);

  return (
    <div className="min-h-full bg-white text-black">
      <main className="mx-auto max-w-3xl px-4 py-10 font-sans">
        <h1 className="text-3xl font-bold tracking-tight">
          Order Packs Calculator
          {apiTargetName ? (
            <span className="ml-2 text-lg font-normal tracking-normal text-neutral-500">
              ({apiTargetName})
            </span>
          ) : null}
        </h1>

        <section className="mt-12">
          <div className="bg-neutral-200 px-3 py-2 font-bold text-neutral-900">Pack Sizes</div>
          <div className="border border-neutral-300">
            {packsLoadError ? (
              <p className="px-3 py-3 text-sm text-red-700" role="alert">
                {packsLoadError}
              </p>
            ) : !packsReady ? (
              <p className="px-3 py-3 text-sm text-neutral-600">Loading pack sizes…</p>
            ) : (
              <div className="divide-y divide-neutral-200">
                {packValues.length === 0 ? (
                  <div className="px-3 py-3">
                    <p className="text-sm text-neutral-600">
                      No pack sizes yet. Add one to configure the calculator.
                    </p>
                  </div>
                ) : (
                  packValues.map((value, i) => (
                    <div key={i} className="flex flex-wrap items-center gap-3 px-3 py-3">
                      <input
                        type="number"
                        min={1}
                        inputMode="numeric"
                        value={value || ""}
                        onChange={(e) => updatePackAt(i, e.target.value)}
                        className="w-28 border-2 border-black px-2 py-1 text-base outline-none focus:ring-2 focus:ring-neutral-400"
                        aria-label={`Pack size ${i + 1}`}
                      />
                      <button
                        type="button"
                        onClick={() => removePackAt(i)}
                        className={btnDanger}
                        aria-label={`Remove pack size ${i + 1}`}
                      >
                        Remove
                      </button>
                    </div>
                  ))
                )}
                {packValues.length < maxPackSizes ? (
                  <div className="flex flex-wrap items-center px-3 py-3 bg-neutral-50">
                    <button type="button" onClick={addPackSize} className={btnSecondary}>
                      Add pack size
                    </button>
                  </div>
                ) : null}
              </div>
            )}
          </div>
          {packValues.length >= maxPackSizes ? (
            <p className="mt-2 text-sm text-neutral-600">Maximum {maxPackSizes} pack sizes.</p>
          ) : null}
          <button
            type="button"
            onClick={() => void handleSubmitPackSizes()}
            disabled={!packsReady || !canSavePacks || packsSavePending}
            className={`mt-4 ${btnPrimary}`}
          >
            {packsSavePending ? "Saving…" : "Submit pack sizes change"}
          </button>
          {packsSaveError ? (
            <p className="mt-2 text-sm text-red-700" role="alert">
              {packsSaveError}
            </p>
          ) : null}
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
              min={1}
              inputMode="numeric"
              value={itemsOrdered}
              onChange={(e) => setItemsOrdered(e.target.value)}
              className="w-28 border border-neutral-400 px-2 py-1 text-base outline-none focus:ring-2 focus:ring-neutral-400"
            />
            <button
              type="button"
              onClick={() => void handleCalculate()}
              disabled={calculatePending}
              className={btnPrimary}
            >
              {calculatePending ? "Calculating…" : "Calculate"}
            </button>
          </div>
          {calculateError ? (
            <p className="mt-2 text-sm text-red-700" role="alert">
              {calculateError}
            </p>
          ) : null}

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
                <div className="border-r border-neutral-300 px-3 py-3 tabular-nums">
                  {row.pack > 0 ? row.pack : ""}
                </div>
                <div className="px-3 py-3 tabular-nums">
                  {row.quantity > 0 ? row.quantity : ""}
                </div>
              </div>
            ))}
          </div>
        </section>
      </main>
    </div>
  );
}
