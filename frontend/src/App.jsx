import { useState } from "react";
import "./App.css";

const API_BASE = (import.meta.env.VITE_API_URL || "").replace(/\/$/, "");
const INITIAL_FORM = { name: "", email: "", phone: "" };

function App() {
  const [form, setForm] = useState(INITIAL_FORM);
  const [submitting, setSubmitting] = useState(false);
  const [status, setStatus] = useState(null); // { type: "success" | "error", message: string }

  function handleChange(event) {
    const { name, value } = event.target;
    setForm((prev) => ({ ...prev, [name]: value }));
    if (status) setStatus(null);
  }

  async function handleSubmit(event) {
    event.preventDefault();
    setSubmitting(true);
    setStatus(null);

    const payload = {
      name: form.name.trim(),
      email: form.email.trim(),
      phone: form.phone.trim(),
    };

    try {
      const response = await fetch(`${API_BASE}/api/contact`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(payload),
      });

      let data = null;
      try {
        data = await response.json();
      } catch {
        data = null;
      }

      if (!response.ok) {
        const message =
          data?.error ||
          "Could not submit your details. Please check your information and try again.";
        setStatus({ type: "error", message });
        return;
      }

      setStatus({
        type: "success",
        message: `Thanks, ${data.name}. We received your details and will be in touch soon.`,
      });
      setForm(INITIAL_FORM);
    } catch {
      setStatus({
        type: "error",
        message: "Unable to reach the server. Please make sure the backend is running and try again.",
      });
    } finally {
      setSubmitting(false);
    }
  }

  return (
    <main className="page">
      <div className="glow glow-warm" aria-hidden="true" />
      <div className="glow glow-cool" aria-hidden="true" />

      <section className="card" aria-labelledby="contact-heading">
        <header className="header">
          <div className="brand-row">
            <svg
              className="brand-icon"
              viewBox="0 0 24 24"
              fill="none"
              stroke="currentColor"
              strokeWidth="1.8"
              strokeLinecap="round"
              strokeLinejoin="round"
              aria-hidden="true"
            >
              <path d="M14.5 4h-5L7 7H4a2 2 0 0 0-2 2v9a2 2 0 0 0 2 2h16a2 2 0 0 0 2-2V9a2 2 0 0 0-2-2h-3l-2.5-3z" />
              <circle cx="12" cy="13" r="3" />
            </svg>
            <p className="eyebrow">Carolinas Photobooths</p>
          </div>
          <h1 id="contact-heading" className="title">
            Get in touch
          </h1>
          <p className="subtitle">
            Leave your details and we&apos;ll reach out about your upcoming event.
          </p>
        </header>

        <form className="form" onSubmit={handleSubmit}>
          <div className="field">
            <label htmlFor="name">Name</label>
            <input
              id="name"
              name="name"
              type="text"
              autoComplete="name"
              placeholder="Jane Doe"
              value={form.name}
              onChange={handleChange}
              required
            />
          </div>

          <div className="field">
            <label htmlFor="email">Email</label>
            <input
              id="email"
              name="email"
              type="email"
              autoComplete="email"
              placeholder="jane@example.com"
              value={form.email}
              onChange={handleChange}
              required
            />
          </div>

          <div className="field">
            <label htmlFor="phone">Phone number</label>
            <input
              id="phone"
              name="phone"
              type="tel"
              autoComplete="tel"
              placeholder="(555) 123-4567"
              value={form.phone}
              onChange={handleChange}
              required
            />
          </div>

          {status && (
            <p
              className={`status status-${status.type}`}
              role={status.type === "error" ? "alert" : "status"}
            >
              {status.message}
            </p>
          )}

          <button className="submit" type="submit" disabled={submitting}>
            {submitting ? (
              <>
                <span className="spinner" aria-hidden="true" />
                Sending…
              </>
            ) : (
              "Request Availability"
            )}
          </button>
        </form>

        <footer className="card-footer">
          <span>Weddings</span>
          <span className="dot" aria-hidden="true">·</span>
          <span>Corporate</span>
          <span className="dot" aria-hidden="true">·</span>
          <span>Private Events</span>
        </footer>
      </section>
    </main>
  );
}

export default App;
