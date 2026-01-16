import { useEffect } from "react";
import { BrowserRouter, Routes, Route, Navigate } from "react-router-dom";
import { Layout } from "@/components/layout/Layout";
import { Settings } from "@/pages/Settings";
import { Tasks } from "@/pages/Tasks";
import { Playground } from "@/pages/Playground";
import { checkWailsEnvironment, isWailsAvailable, getWailsStatusMessage } from "@/lib/wails";
import "@/index.css";

function App() {
  useEffect(() => {
    // Check Wails environment on mount
    checkWailsEnvironment();
    
    // Show warning banner if not running through Wails
    if (!isWailsAvailable()) {
      console.warn(getWailsStatusMessage());
    }
  }, []);

  return (
    <BrowserRouter>
      <Routes>
        <Route path="/" element={<Layout />}>
          <Route index element={<Navigate to="/settings" replace />} />
          <Route path="settings" element={<Settings />} />
          <Route path="tasks" element={<Tasks />} />
          <Route path="playground" element={<Playground />} />
        </Route>
      </Routes>
    </BrowserRouter>
  );
}

export default App;
