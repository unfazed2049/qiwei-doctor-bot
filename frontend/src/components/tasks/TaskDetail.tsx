import { Card } from "@/components/ui/card";
import { Badge } from "@/components/ui/badge";
import type { Task, ExtractedData } from "@/types";
import { formatDuration, formatDateTime } from "@/lib/utils";

interface TaskDetailProps {
  task: Task;
}

export function TaskDetail({ task }: TaskDetailProps) {
  let extractedData: ExtractedData | null = null;

  try {
    if (task.extracted_data) {
      extractedData = JSON.parse(task.extracted_data);
    }
  } catch (err) {
    console.error("Failed to parse extracted data:", err);
  }

  return (
    <div className="space-y-4">
      {/* Task Info */}
      <Card className="p-6">
        <h3 className="text-lg font-semibold mb-4">任务信息</h3>
        <div className="space-y-3">
          <div className="flex justify-between">
            <span className="text-slate-600">文件名:</span>
            <span className="font-medium">{task.file_name}</span>
          </div>
          <div className="flex justify-between">
            <span className="text-slate-600">文件类型:</span>
            <span className="font-medium uppercase">{task.file_type}</span>
          </div>
          <div className="flex justify-between">
            <span className="text-slate-600">状态:</span>
            <span>{getStatusBadge(task.status)}</span>
          </div>
          <div className="flex justify-between">
            <span className="text-slate-600">创建时间:</span>
            <span>{formatDateTime(task.created_at)}</span>
          </div>
          {task.started_at && (
            <div className="flex justify-between">
              <span className="text-slate-600">开始时间:</span>
              <span>{formatDateTime(task.started_at)}</span>
            </div>
          )}
          {task.completed_at && (
            <div className="flex justify-between">
              <span className="text-slate-600">完成时间:</span>
              <span>{formatDateTime(task.completed_at)}</span>
            </div>
          )}
          {task.duration_ms && (
            <div className="flex justify-between">
              <span className="text-slate-600">处理时长:</span>
              <span>{formatDuration(task.duration_ms)}</span>
            </div>
          )}
        </div>
      </Card>

      {/* Error Message */}
      {task.status === "failed" && task.error_message && (
        <Card className="p-6 border-red-200 bg-red-50">
          <h3 className="text-lg font-semibold mb-2 text-red-900">错误信息</h3>
          <p className="text-red-700">{task.error_message}</p>
        </Card>
      )}

      {/* Extracted Data */}
      {extractedData && (
        <Card className="p-6">
          <h3 className="text-lg font-semibold mb-4">提取的信息</h3>
          <div className="space-y-3">
            {Object.entries(extractedData).map(([key, value]) => (
              <div key={key} className="flex justify-between">
                <span className="text-slate-600">{key}:</span>
                <span className="font-medium">{value || "无"}</span>
              </div>
            ))}
          </div>
        </Card>
      )}

      {/* Feishu Record ID */}
      {task.feishu_record_id && (
        <Card className="p-6">
          <h3 className="text-lg font-semibold mb-2">飞书记录</h3>
          <p className="text-sm text-slate-600">
            记录ID: <span className="font-mono">{task.feishu_record_id}</span>
          </p>
        </Card>
      )}

      {/* File Path */}
      <Card className="p-6">
        <h3 className="text-lg font-semibold mb-2">文件路径</h3>
        <p className="text-sm text-slate-600 break-all font-mono">
          {task.file_path}
        </p>
      </Card>
    </div>
  );
}

function getStatusBadge(status: string) {
  switch (status) {
    case "completed":
      return <Badge variant="success">已完成</Badge>;
    case "processing":
      return <Badge variant="processing">处理中</Badge>;
    case "failed":
      return <Badge variant="destructive">失败</Badge>;
    case "pending":
      return <Badge variant="warning">等待中</Badge>;
    default:
      return <Badge variant="secondary">{status}</Badge>;
  }
}
