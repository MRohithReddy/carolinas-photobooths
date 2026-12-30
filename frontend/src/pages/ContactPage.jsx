import { useEffect, useState } from "react";
import "../App.css";

const API_BASE = (import.meta.env.VITE_API_URL || "").replace(/\/$/, "");
const INITIAL_FORM = { name: "", email: "", phone: "" };
const SUBMIT_COOLDOWN_SECONDS = 60;
const COOLDOWN_STORAGE_KEY = "contactSubmitCooldownUntil";

function getStoredCooldownUntil() {
  try {
    const raw = window.localStorage.getItem(COOLDOWN_STORAGE_KEY);
    const until = Number(raw);
    if (Number.isFinite(until) && until > Date.now()) {
      return until;
    }
    window.localStorage.removeItem(COOLDOWN_STORAGE_KEY);
  } catch {
    // Ignore storage errors (e.g. private browsing restrictions).
  }
  return 0;
}

function getRemainingSeconds(until) {
  if (!until) return 0;
  return Math.max(0, Math.ceil((until - Date.now()) / 1000));
}

function ContactPage() {
  const [form, setForm] = useState(INITIAL_FORM);
  const [submitting, setSubmitting] = useState(false);
  const [cooldownUntil, setCooldownUntil] = useState(getStoredCooldownUntil);
  const [cooldownSeconds, setCooldownSeconds] = useState(() =>
    getRemainingSeconds(getStoredCooldownUntil())
  );
  const [status, setStatus] = useState(null); // { type: "success" | "error", message: string }

  useEffect(() => {
    if (!cooldownUntil) {
      setCooldownSeconds(0);
      return undefined;
    }

    const updateRemaining = () => {
      const remaining = getRemainingSeconds(cooldownUntil);
      setCooldownSeconds(remaining);
      if (remaining === 0) {
        setCooldownUntil(0);
        try {
          window.localStorage.removeItem(COOLDOWN_STORAGE_KEY);
        } catch {
          // Ignore storage errors.
        }
      }
    };

    updateRemaining();
    const timerId = window.setInterval(updateRemaining, 1000);
    return () => window.clearInterval(timerId);
  }, [cooldownUntil]);

  function startCooldown(seconds = SUBMIT_COOLDOWN_SECONDS) {
    const safeSeconds = Math.max(1, Math.ceil(seconds));
    const until = Date.now() + safeSeconds * 1000;
    setCooldownUntil(until);
    setCooldownSeconds(safeSeconds);
    try {
      window.localStorage.setItem(COOLDOWN_STORAGE_KEY, String(until));
    } catch {
      // Ignore storage errors.
    }
  }

  function handleChange(event) {
    const { name, value } = event.target;
    setForm((prev) => ({ ...prev, [name]: value }));
    if (status) setStatus(null);
  }

  async function handleSubmit(event) {
    event.preventDefault();
    if (submitting || cooldownSeconds > 0) return;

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
        if (response.status === 429) {
          const retryAfter = Number.parseInt(
            response.headers.get("Retry-After") || "",
            10
          );
          startCooldown(
            Number.isFinite(retryAfter) && retryAfter > 0
              ? retryAfter
              : SUBMIT_COOLDOWN_SECONDS
          );
        }
        const message =
          data?.error || "Could not submit your details. Please try again.";
        setStatus({ type: "error", message });
        return;
      }

      setStatus({
        type: "success",
        message: `Thanks, ${data.name}. We received your details and will be in touch soon.`,
      });
      setForm(INITIAL_FORM);
      startCooldown(SUBMIT_COOLDOWN_SECONDS);
    } catch {
      setStatus({
        type: "error",
        message: "Unable to reach the server.",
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
            Leave your details and we&apos;ll reach out about your upcoming
            event.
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

          <button
            className="submit"
            type="submit"
            disabled={submitting || cooldownSeconds > 0}
          >
            {submitting ? (
              <>
                <span className="spinner" aria-hidden="true" />
                Sending…
              </>
            ) : cooldownSeconds > 0 ? (
              `Request Availability (${cooldownSeconds}s)`
            ) : (
              "Request Availability"
            )}
          </button>
        </form>

        <footer className="card-footer">
          <span>Weddings</span>
          <span className="dot" aria-hidden="true">
            ·
          </span>
          <span>Corporate</span>
          <span className="dot" aria-hidden="true">
            ·
          </span>
          <span>Private Events</span>
        </footer>
      </section>
    </main>
  );
}

export default ContactPage;
