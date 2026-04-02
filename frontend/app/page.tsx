"use client";

function handleSubmitPackSizes() {
  // TODO Placeholder — wire to API or state later
}

function handleCalculate() {
  // TODO Placeholder — wire to calculation or API later
}

export default function Home() {
  const displayRows = [ //TODO get from server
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
                  defaultValue=""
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
              defaultValue="263"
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
                    className="w-28 border-2 border-black px-2 py-1 text-base bg-white"
                    tabIndex={-1}
                    aria-label={`Result pack ${idx + 1}`}
                  />
                </div>
                <div className="px-3 py-3">
                  <input
                    type="text"
                    readOnly
                    value={row.quantity > 0 ? String(row.quantity) : ""}
                    className="w-28 border-2 border-black px-2 py-1 text-base bg-white"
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
