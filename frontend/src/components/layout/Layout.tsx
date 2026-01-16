import { Outlet } from "react-router-dom";
import { Sidebar } from "./Sidebar";
import { WailsWarningBanner } from "@/components/WailsWarningBanner";

export function Layout() {
  return (
    <div className="flex h-screen overflow-hidden bg-slate-50">
      <Sidebar />
      <main className="flex-1 overflow-auto flex flex-col">
        <WailsWarningBanner />
        <div className="flex-1">
          <Outlet />
        </div>
      </main>
    </div>
  );
}
