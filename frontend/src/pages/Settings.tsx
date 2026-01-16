import { useSettings } from "@/hooks/useSettings";
import { SettingsForm } from "@/components/settings/SettingsForm";

export function Settings() {
  const { settings, loading, error, saving, saveSettings } = useSettings();

  if (loading) {
    return (
      <div className="flex items-center justify-center h-full">
        <div className="text-center space-y-4">
          <div className="animate-spin rounded-full h-12 w-12 border-b-2 border-slate-900 mx-auto"></div>
          <p className="text-slate-600">加载设置中...</p>
        </div>
      </div>
    );
  }

  return (
    <div className="p-8 max-w-4xl mx-auto">
      <div className="mb-8">
        <h1 className="text-3xl font-bold text-slate-900">系统设置</h1>
        <p className="text-slate-600 mt-2">配置文件处理和外部服务集成</p>
      </div>

      <SettingsForm
        initialSettings={settings}
        onSave={saveSettings}
        saving={saving}
        error={error}
      />
    </div>
  );
}
