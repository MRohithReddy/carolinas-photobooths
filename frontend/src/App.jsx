import { lazy, Suspense, useCallback, useEffect, useState } from "react";
import ContactPage from "./pages/ContactPage.jsx";

const AdminPage = lazy(() => import("./pages/AdminPage.jsx"));

function isAdminRoute(pathname) {
  const normalized = pathname.replace(/\/+$/, "") || "/";
  return normalized === "/admin" || normalized.startsWith("/admin/");
}

function AdminLoadingFallback() {
  return (
    <main className="page">
      <div className="glow glow-warm" aria-hidden="true" />
      <div className="glow glow-cool" aria-hidden="true" />
      <p className="subtitle" role="status">
        Loading admin portal…
      </p>
    </main>
  );
}

function App() {
  const [pathname, setPathname] = useState(() => window.location.pathname);

  useEffect(() => {
    const handlePopState = () => setPathname(window.location.pathname);
    window.addEventListener("popstate", handlePopState);
    return () => window.removeEventListener("popstate", handlePopState);
  }, []);

  const adminView = isAdminRoute(pathname);

  useEffect(() => {
    document.title = adminView
      ? "Admin — Carolinas Photobooths"
      : "Contact — Carolinas Photobooths";
  }, [adminView]);

  const navigate = useCallback((nextPath) => {
    if (window.location.pathname === nextPath) return;
    window.history.pushState(null, "", nextPath);
    setPathname(nextPath);
  }, []);

  if (adminView) {
    return (
      <Suspense fallback={<AdminLoadingFallback />}>
        <AdminPage onNavigate={navigate} />
      </Suspense>
    );
  }

  return <ContactPage />;
}

export default App;
