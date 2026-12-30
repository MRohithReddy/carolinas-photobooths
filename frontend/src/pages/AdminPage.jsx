import { useCallback, useEffect, useState } from "react";
import "../App.css";
import "./AdminPage.css";

const API_BASE = (import.meta.env.VITE_API_URL || "").replace(/\/$/, "");
const PAGE_SIZE_OPTIONS = [10, 20, 50, 100];
const DEFAULT_PAGE = 1;
const DEFAULT_PAGE_SIZE = 10;

function readInitialQueryParams() {
  const params = new URLSearchParams(window.location.search);
  const rawPage = Number.parseInt(params.get("page") || "", 10);
  const rawPageSize = Number.parseInt(params.get("pageSize") || "", 10);

  return {
    page: Number.isFinite(rawPage) && rawPage >= 1 ? rawPage : DEFAULT_PAGE,
    pageSize: PAGE_SIZE_OPTIONS.includes(rawPageSize)
      ? rawPageSize
      : DEFAULT_PAGE_SIZE,
  };
}

function AdminPage({ onNavigate }) {
  const initial = readInitialQueryParams();
  const [page, setPage] = useState(initial.page);
  const [pageSize, setPageSize] = useState(initial.pageSize);
  const [refreshTick, setRefreshTick] = useState(0);

  const [rows, setRows] = useState([]);
  const [total, setTotal] = useState(0);
  const [totalPages, setTotalPages] = useState(0);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);

  useEffect(() => {
    const params = new URLSearchParams(window.location.search);
    params.set("page", String(page));
    params.set("pageSize", String(pageSize));
    const nextUrl = `${window.location.pathname}?${params.toString()}`;
    window.history.replaceState(null, "", nextUrl);
  }, [page, pageSize]);

  const fetchContacts = useCallback(
    async (signal) => {
      setLoading(true);
      setError(null);

      try {
        const url = `${API_BASE}/api/admin/contacts?page=${page}&pageSize=${pageSize}`;
        const response = await fetch(url, { signal });

        let payload = null;
        try {
          payload = await response.json();
        } catch {
          payload = null;
        }

        if (!response.ok) {
          setError(payload?.error || "Failed to load customer submissions.");
          return;
        }

        const data = Array.isArray(payload?.data) ? payload.data : [];
        const nextTotal = Number.isFinite(payload?.total) ? payload.total : 0;
        const nextTotalPages = Number.isFinite(payload?.totalPages)
          ? payload.totalPages
          : 0;

        // If the user is on a page past the end (e.g. via URL param or deleted rows),
        // jump back to the last valid page automatically.
        if (nextTotalPages > 0 && page > nextTotalPages) {
          setPage(nextTotalPages);
          return;
        }

        setRows(data);
        setTotal(nextTotal);
        setTotalPages(nextTotalPages);
      } catch (err) {
        if (err.name === "AbortError") return;
        setError("Unable to reach the server.");
      } finally {
        if (!signal.aborted) {
          setLoading(false);
        }
      }
    },
    [page, pageSize],
  );

  useEffect(() => {
    const controller = new AbortController();
    fetchContacts(controller.signal);
    return () => controller.abort();
  }, [fetchContacts, refreshTick]);

  function handlePageSizeChange(event) {
    const nextSize = Number.parseInt(event.target.value, 10);
    if (!PAGE_SIZE_OPTIONS.includes(nextSize)) return;
    setPageSize(nextSize);
    setPage(1);
  }

  function handleRefresh() {
    setRefreshTick((tick) => tick + 1);
  }

  function handleBackClick(event) {
    if (!onNavigate) return;
    event.preventDefault();
    onNavigate("/");
  }

  const startIndex =
    total === 0 || rows.length === 0 ? 0 : (page - 1) * pageSize + 1;
  const endIndex = startIndex === 0 ? 0 : startIndex + rows.length - 1;
  const canGoPrev = page > 1 && !loading;
  const canGoNext = totalPages > 0 && page < totalPages && !loading;

  return (
    <main className="page admin-page">
      <div className="glow glow-warm" aria-hidden="true" />
      <div className="glow glow-cool" aria-hidden="true" />

      <section className="card admin-card" aria-labelledby="admin-heading">
        <header className="admin-header">
          <div>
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
                <path d="M12 22s8-4 8-10V5l-8-3-8 3v7c0 6 8 10 8 10z" />
              </svg>
              <p className="eyebrow">Carolinas Photobooths · Admin</p>
            </div>
            <h1 id="admin-heading" className="title admin-title">
              Customer Inquiries
            </h1>
            <p className="subtitle">
              Submissions stored in database, newest first.
            </p>
          </div>

          <div className="admin-actions">
            <span className="admin-count" aria-live="polite">
              {total} {total === 1 ? "record" : "records"}
            </span>
            <button
              type="button"
              className="admin-btn"
              onClick={handleRefresh}
              disabled={loading}
            >
              {loading ? "Loading…" : "Refresh"}
            </button>
            <a href="/" className="admin-btn" onClick={handleBackClick}>
              Contact Form
            </a>
          </div>
        </header>

        {error && (
          <div className="admin-status-row">
            <p className="status status-error" role="alert">
              {error}
            </p>
            <button
              type="button"
              className="admin-btn admin-btn-primary"
              onClick={handleRefresh}
            >
              Retry
            </button>
          </div>
        )}

        <div className="admin-table-wrap">
          {loading && rows.length === 0 ? (
            <div className="admin-state" role="status">
              <span className="admin-spinner" aria-hidden="true" />
              <span>Loading submissions…</span>
            </div>
          ) : !loading && rows.length === 0 && !error ? (
            <div className="admin-state">
              <span>No customer submissions found yet.</span>
            </div>
          ) : (
            <table className="admin-table" aria-busy={loading}>
              <thead>
                <tr>
                  <th scope="col" className="admin-col-id">
                    ID
                  </th>
                  <th scope="col">Name</th>
                  <th scope="col">Email</th>
                  <th scope="col">Phone</th>
                </tr>
              </thead>
              <tbody>
                {rows.map((customer) => (
                  <tr key={customer.id}>
                    <td className="admin-col-id">{customer.id}</td>
                    <td className="admin-name-cell">{customer.name}</td>
                    <td>
                      <a
                        className="admin-link"
                        href={`mailto:${customer.email}`}
                      >
                        {customer.email}
                      </a>
                    </td>
                    <td className="admin-phone-cell">
                      <a className="admin-link" href={`tel:${customer.phone}`}>
                        {customer.phone}
                      </a>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          )}
        </div>

        <footer className="admin-pagination" aria-label="Pagination controls">
          <div className="admin-pagination-left">
            <p className="admin-range">
              {total === 0
                ? "Showing 0 of 0"
                : `Showing ${startIndex}–${endIndex} of ${total}`}
            </p>

            <label className="admin-page-size" htmlFor="page-size-select">
              <span>Rows per page</span>
              <select
                id="page-size-select"
                value={pageSize}
                onChange={handlePageSizeChange}
                disabled={loading}
              >
                {PAGE_SIZE_OPTIONS.map((size) => (
                  <option key={size} value={size}>
                    {size}
                  </option>
                ))}
              </select>
            </label>
          </div>

          <div className="admin-pagination-right">
            <button
              type="button"
              className="admin-btn admin-page-btn"
              onClick={() => setPage(1)}
              disabled={!canGoPrev}
              aria-label="First page"
            >
              First
            </button>
            <button
              type="button"
              className="admin-btn admin-page-btn"
              onClick={() => setPage((p) => Math.max(1, p - 1))}
              disabled={!canGoPrev}
              aria-label="Previous page"
            >
              Previous
            </button>
            <span className="admin-page-indicator">
              Page {totalPages === 0 ? 0 : page} of {totalPages}
            </span>
            <button
              type="button"
              className="admin-btn admin-page-btn"
              onClick={() => setPage((p) => Math.min(totalPages, p + 1))}
              disabled={!canGoNext}
              aria-label="Next page"
            >
              Next
            </button>
            <button
              type="button"
              className="admin-btn admin-page-btn"
              onClick={() => setPage(totalPages)}
              disabled={!canGoNext}
              aria-label="Last page"
            >
              Last
            </button>
          </div>
        </footer>
      </section>
    </main>
  );
}

export default AdminPage;
