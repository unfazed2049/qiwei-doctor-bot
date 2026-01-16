import { useState, useEffect } from "react";
import { GetSettings, SaveSettings } from "../../wailsjs/go/main/App";
import { config } from "../../wailsjs/go/models";

type Settings = config.Settings;

export function useSettings() {
  const [settings, setSettings] = useState<Settings | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [saving, setSaving] = useState(false);

  const loadSettings = async () => {
    try {
      setLoading(true);
      setError(null);
      const data = await GetSettings();
      setSettings(data);
    } catch (err) {
      setError(err instanceof Error ? err.message : "加载设置失败");
    } finally {
      setLoading(false);
    }
  };

  const saveSettings = async (newSettings: Settings) => {
    try {
      setSaving(true);
      setError(null);
      await SaveSettings(newSettings);
      setSettings(newSettings);
      return true;
    } catch (err) {
      setError(err instanceof Error ? err.message : "保存设置失败");
      return false;
    } finally {
      setSaving(false);
    }
  };

  useEffect(() => {
    loadSettings();
  }, []);

  return {
    settings,
    loading,
    error,
    saving,
    saveSettings,
    reloadSettings: loadSettings,
  };
}
