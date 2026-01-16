import { Card } from "@/components/ui/card";
import { Badge } from "@/components/ui/badge";
import { CheckCircle, XCircle, AlertCircle } from "lucide-react";
import type { ExtractedData } from "@/types";

interface ResultDisplayProps {
  result: {
    status: string;
    message?: string;
    data?: ExtractedData;
    error?: string;
  } | null;
  loading: boolean;
}

export function ResultDisplay({ result, loading }: ResultDisplayProps) {
  if (loading) {
    return (
      <Card className="p-6">
        <h2 className="text-xl font-semibold mb-4">处理结果</h2>
        <div className="flex items-center justify-center py-12">
          <div className="space-y-4 text-center">
            <div className="animate-spin rounded-full h-12 w-12 border-b-2 border-blue-500 mx-auto"></div>
            <p className="text-slate-600">正在处理文件，请稍候...</p>
          </div>
        </div>
      </Card>
    );
  }

  if (!result) {
    return (
      <Card className="p-6">
        <h2 className="text-xl font-semibold mb-4">处理结果</h2>
        <div className="flex items-center justify-center py-12">
          <div className="text-center space-y-3">
            <AlertCircle className="h-12 w-12 text-slate-400 mx-auto" />
            <p className="text-slate-500">上传文件后将在此显示识别结果</p>
          </div>
        </div>
      </Card>
    );
  }

  return (
    <Card className="p-6">
      <div className="flex items-center justify-between mb-6">
        <h2 className="text-xl font-semibold">处理结果</h2>
        {result.status === "success" ? (
          <Badge variant="success" className="flex items-center gap-2">
            <CheckCircle className="h-4 w-4" />
            成功
          </Badge>
        ) : (
          <Badge variant="destructive" className="flex items-center gap-2">
            <XCircle className="h-4 w-4" />
            失败
          </Badge>
        )}
      </div>

      {result.error && (
        <div className="mb-6 p-4 bg-red-50 border border-red-200 rounded-lg">
          <p className="text-red-700">{result.error}</p>
        </div>
      )}

      {result.message && (
        <div className="mb-6 p-4 bg-blue-50 border border-blue-200 rounded-lg">
          <p className="text-blue-700">{result.message}</p>
        </div>
      )}

      {result.data && (
        <div className="space-y-4">
          <h3 className="font-semibold text-slate-900">提取的医生信息</h3>
          <div className="bg-slate-50 rounded-lg p-4 space-y-3">
            {Object.entries(result.data).map(([key, value]) => (
              <div
                key={key}
                className="flex justify-between items-start py-2 border-b border-slate-200 last:border-0"
              >
                <span className="text-slate-600 font-medium min-w-[100px]">
                  {key}
                </span>
                <span className="text-slate-900 text-right flex-1">
                  {value || (
                    <span className="text-slate-400 italic">无</span>
                  )}
                </span>
              </div>
            ))}
          </div>

          <div className="mt-6 p-4 bg-yellow-50 border border-yellow-200 rounded-lg">
            <p className="text-sm text-yellow-900">
              <strong>温馨提示：</strong>
              请核对提取的信息是否准确。测试模式下的数据不会自动同步到飞书。
            </p>
          </div>
        </div>
      )}
    </Card>
  );
}
