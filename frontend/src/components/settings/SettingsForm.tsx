import { useState, useEffect } from "react";
import { config } from "../../../wailsjs/go/models";
import { Button } from "@/components/ui/button";

type Settings = config.Settings;
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import { Folder, Save, AlertCircle, Trash2, Database } from "lucide-react";
import { CleanupCache, GetCacheSize, RunBackupNow } from "../../../wailsjs/go/main/App";

interface SettingsFormProps {
  initialSettings: Settings | null;
  onSave: (settings: Settings) => Promise<boolean>;
  saving: boolean;
  error: string | null;
}

export function SettingsForm({
  initialSettings,
  onSave,
  saving,
  error,
}: SettingsFormProps) {
  const [formData, setFormData] = useState<Settings>({
    wechat_path: "",
    backup_path: "",
    retention_days: 30,
    bailian_base_url: "https://dashscope.aliyuncs.com/compatible-mode/v1",
    bailian_api_key: "",
    feishu_app_id: "",
    feishu_app_secret: "",
    feishu_app_token: "",
    feishu_table_id: "",
  });

  const [saveSuccess, setSaveSuccess] = useState(false);
  const [cacheSize, setCacheSize] = useState<string>("计算中...");
  const [cleaningCache, setCleaningCache] = useState(false);
  const [backingUp, setBackingUp] = useState(false);
  const [operationMessage, setOperationMessage] = useState<{type: 'success' | 'error', text: string} | null>(null);

  useEffect(() => {
    if (initialSettings) {
      setFormData(initialSettings);
    }
  }, [initialSettings]);

  useEffect(() => {
    loadCacheSize();
  }, []);

  const loadCacheSize = async () => {
    try {
      const size = await GetCacheSize();
      setCacheSize(size);
    } catch (err) {
      setCacheSize("0 B");
    }
  };

  const handleChange = (field: keyof Settings, value: string | number) => {
    setFormData((prev) => ({ ...prev, [field]: value }));
    setSaveSuccess(false);
  };

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    const success = await onSave(formData);
    if (success) {
      setSaveSuccess(true);
      setTimeout(() => setSaveSuccess(false), 3000);
    }
  };

  const handleCleanupCache = async () => {
    setCleaningCache(true);
    setOperationMessage(null);
    try {
      const freedSpace = await CleanupCache();
      setOperationMessage({
        type: 'success',
        text: `缓存清理成功！释放了 ${freedSpace} 空间`
      });
      await loadCacheSize();
      setTimeout(() => setOperationMessage(null), 5000);
    } catch (err) {
      setOperationMessage({
        type: 'error',
        text: `清理失败: ${err}`
      });
    } finally {
      setCleaningCache(false);
    }
  };

  const handleBackupNow = async () => {
    setBackingUp(true);
    setOperationMessage(null);
    try {
      await RunBackupNow();
      setOperationMessage({
        type: 'success',
        text: '备份成功完成！'
      });
      setTimeout(() => setOperationMessage(null), 5000);
    } catch (err) {
      setOperationMessage({
        type: 'error',
        text: `备份失败: ${err}`
      });
    } finally {
      setBackingUp(false);
    }
  };

  return (
    <form onSubmit={handleSubmit} className="space-y-6">
      {/* File Configuration */}
      <Card>
        <CardHeader>
          <CardTitle className="flex items-center gap-2">
            <Folder className="w-5 h-5" />
            文件配置
          </CardTitle>
          <CardDescription>配置微信文件目录和备份设置</CardDescription>
        </CardHeader>
        <CardContent className="space-y-4">
          <div className="space-y-2">
            <Label htmlFor="wechat_path">微信文件路径</Label>
            <Input
              id="wechat_path"
              placeholder="/path/to/wechat/files"
              value={formData.wechat_path}
              onChange={(e) => handleChange("wechat_path", e.target.value)}
            />
            <p className="text-xs text-slate-500">
              微信文件存储目录，用于监控新文件
            </p>
          </div>

          <div className="space-y-2">
            <Label htmlFor="backup_path">备份路径</Label>
            <Input
              id="backup_path"
              placeholder="/path/to/backup"
              value={formData.backup_path}
              onChange={(e) => handleChange("backup_path", e.target.value)}
            />
            <p className="text-xs text-slate-500">历史文件备份存储位置</p>
          </div>

          <div className="space-y-2">
            <Label htmlFor="retention_days">保留天数</Label>
            <Input
              id="retention_days"
              type="number"
              min="1"
              max="365"
              value={formData.retention_days}
              onChange={(e) =>
                handleChange("retention_days", parseInt(e.target.value) || 30)
              }
            />
            <p className="text-xs text-slate-500">备份文件保留天数（1-365）</p>
          </div>
        </CardContent>
      </Card>

      {/* Operations */}
      <Card>
        <CardHeader>
          <CardTitle className="flex items-center gap-2">
            <Database className="w-5 h-5" />
            系统操作
          </CardTitle>
          <CardDescription>缓存管理和备份操作</CardDescription>
        </CardHeader>
        <CardContent className="space-y-4">
          <div className="flex items-center justify-between p-4 border rounded-lg">
            <div>
              <p className="font-medium">清理缓存</p>
              <p className="text-sm text-slate-500">
                当前缓存大小: {cacheSize}
              </p>
            </div>
            <Button
              type="button"
              variant="outline"
              onClick={handleCleanupCache}
              disabled={cleaningCache}
              className="gap-2"
            >
              <Trash2 className="w-4 h-4" />
              {cleaningCache ? "清理中..." : "清理缓存"}
            </Button>
          </div>

          <div className="flex items-center justify-between p-4 border rounded-lg">
            <div>
              <p className="font-medium">立即备份</p>
              <p className="text-sm text-slate-500">
                手动触发备份任务
              </p>
            </div>
            <Button
              type="button"
              variant="outline"
              onClick={handleBackupNow}
              disabled={backingUp}
              className="gap-2"
            >
              <Folder className="w-4 h-4" />
              {backingUp ? "备份中..." : "立即备份"}
            </Button>
          </div>
        </CardContent>
      </Card>

      {/* Bailian AI Configuration */}
      <Card>
        <CardHeader>
          <CardTitle>阿里云百炼配置</CardTitle>
          <CardDescription>AI模型识别服务配置</CardDescription>
        </CardHeader>
        <CardContent className="space-y-4">
          <div className="space-y-2">
            <Label htmlFor="bailian_base_url">Base URL</Label>
            <Input
              id="bailian_base_url"
              placeholder="https://dashscope.aliyuncs.com/compatible-mode/v1"
              value={formData.bailian_base_url}
              onChange={(e) => handleChange("bailian_base_url", e.target.value)}
            />
          </div>

          <div className="space-y-2">
            <Label htmlFor="bailian_api_key">API Key</Label>
            <Input
              id="bailian_api_key"
              type="password"
              placeholder="sk-xxxxxxxxxxxxx"
              value={formData.bailian_api_key}
              onChange={(e) => handleChange("bailian_api_key", e.target.value)}
            />
          </div>
        </CardContent>
      </Card>

      {/* Feishu Configuration */}
      <Card>
        <CardHeader>
          <CardTitle>飞书多维表格配置</CardTitle>
          <CardDescription>数据同步目标配置</CardDescription>
        </CardHeader>
        <CardContent className="space-y-4">
          <div className="grid grid-cols-2 gap-4">
            <div className="space-y-2">
              <Label htmlFor="feishu_app_id">App ID</Label>
              <Input
                id="feishu_app_id"
                placeholder="cli_xxxxxxxxxxxxx"
                value={formData.feishu_app_id}
                onChange={(e) => handleChange("feishu_app_id", e.target.value)}
              />
            </div>

            <div className="space-y-2">
              <Label htmlFor="feishu_app_secret">App Secret</Label>
              <Input
                id="feishu_app_secret"
                type="password"
                placeholder="xxxxxxxxxxxxx"
                value={formData.feishu_app_secret}
                onChange={(e) =>
                  handleChange("feishu_app_secret", e.target.value)
                }
              />
            </div>
          </div>

          <div className="space-y-2">
            <Label htmlFor="feishu_app_token">App Token</Label>
            <Input
              id="feishu_app_token"
              placeholder="bascxxxxxxxxxxxxx"
              value={formData.feishu_app_token}
              onChange={(e) => handleChange("feishu_app_token", e.target.value)}
            />
          </div>

          <div className="space-y-2">
            <Label htmlFor="feishu_table_id">Table ID</Label>
            <Input
              id="feishu_table_id"
              placeholder="tblxxxxxxxxxxxxx"
              value={formData.feishu_table_id}
              onChange={(e) => handleChange("feishu_table_id", e.target.value)}
            />
          </div>
        </CardContent>
      </Card>

      {/* Operation Messages */}
      {operationMessage && (
        <div className={`flex items-center gap-2 p-4 border rounded-lg ${
          operationMessage.type === 'success' 
            ? 'bg-green-50 border-green-200 text-green-800'
            : 'bg-red-50 border-red-200 text-red-800'
        }`}>
          {operationMessage.type === 'success' ? '✓' : <AlertCircle className="w-5 h-5" />}
          <span>{operationMessage.text}</span>
        </div>
      )}

      {/* Error/Success Messages */}
      {error && (
        <div className="flex items-center gap-2 p-4 bg-red-50 border border-red-200 rounded-lg text-red-800">
          <AlertCircle className="w-5 h-5" />
          <span>{error}</span>
        </div>
      )}

      {saveSuccess && (
        <div className="flex items-center gap-2 p-4 bg-green-50 border border-green-200 rounded-lg text-green-800">
          <span>✓ 设置保存成功！</span>
        </div>
      )}

      {/* Submit Button */}
      <div className="flex justify-end">
        <Button type="submit" disabled={saving} className="gap-2">
          <Save className="w-4 h-4" />
          {saving ? "保存中..." : "保存设置"}
        </Button>
      </div>
    </form>
  );
}
