import { Link, useLocation } from "react-router-dom";
import { Settings, ListTodo, TestTube } from "lucide-react";
import { cn } from "@/lib/utils";

const menuItems = [
  {
    path: "/settings",
    label: "设置",
    icon: Settings,
  },
  {
    path: "/tasks",
    label: "任务日志",
    icon: ListTodo,
  },
  {
    path: "/playground",
    label: "测试",
    icon: TestTube,
  },
];

export function Sidebar() {
  const location = useLocation();

  return (
    <aside className="w-64 border-r border-slate-200 bg-white flex flex-col">
      <div className="p-6 border-b border-slate-200">
        <h1 className="text-xl font-bold text-slate-900">微信文件处理</h1>
        <p className="text-xs text-slate-500 mt-1">Doctor Bot</p>
      </div>

      <nav className="flex-1 p-4">
        <ul className="space-y-2">
          {menuItems.map((item) => {
            const isActive = location.pathname === item.path;
            const Icon = item.icon;

            return (
              <li key={item.path}>
                <Link
                  to={item.path}
                  className={cn(
                    "flex items-center gap-3 px-4 py-3 rounded-lg transition-colors",
                    isActive
                      ? "bg-slate-900 text-white"
                      : "text-slate-700 hover:bg-slate-100"
                  )}
                >
                  <Icon className="w-5 h-5" />
                  <span className="font-medium">{item.label}</span>
                </Link>
              </li>
            );
          })}
        </ul>
      </nav>

      <div className="p-4 border-t border-slate-200">
        <p className="text-xs text-slate-500 text-center">v1.0.0</p>
      </div>
    </aside>
  );
}
