import { AlertTriangle, Server, Check } from "lucide-react";
import { isWailsAvailable } from "@/lib/wails";

export function WailsWarningBanner() {
  if (isWailsAvailable()) {
    return null;
  }

  return (
    <div className="bg-blue-50 border-b border-blue-200 px-4 py-3">
      <div className="max-w-7xl mx-auto flex items-start gap-3">
        <Server className="h-5 w-5 text-blue-600 flex-shrink-0 mt-0.5" />
        <div className="flex-1">
          <h3 className="text-sm font-medium text-blue-800 flex items-center gap-2">
            开发模式：HTTP API
            <Check className="h-4 w-4 text-green-600" />
          </h3>
          <p className="mt-1 text-sm text-blue-700">
            应用正在使用 HTTP API 模式运行 (localhost:8080)。所有功能正常可用。
          </p>
          <p className="mt-1 text-xs text-blue-600">
            💡 这是因为 Wails GUI 在 Linux 上存在已知问题,已自动切换到 HTTP API 模式。
          </p>
        </div>
      </div>
    </div>
  );
}
