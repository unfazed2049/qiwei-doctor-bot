import { useState } from "react";
import { useTasks } from "@/hooks/useTasks";
import { Button } from "@/components/ui/button";
import { Badge } from "@/components/ui/badge";
import { Card } from "@/components/ui/card";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import { TaskDetail } from "@/components/tasks/TaskDetail";
import { formatDateTime, formatDuration } from "@/lib/utils";
import type { Task } from "@/types";
import { RefreshCw, X, Eye } from "lucide-react";

export function Tasks() {
  const [statusFilter, setStatusFilter] = useState<string>("");
  const [selectedTask, setSelectedTask] = useState<Task | null>(null);
  const { tasks, loading, error, refreshTasks, deleteTask } = useTasks(
    statusFilter,
    true
  );

  const handleDelete = async (id: string, e: React.MouseEvent) => {
    e.stopPropagation();
    if (!confirm("确定要删除这个任务吗？")) return;
    
    try {
      await deleteTask(id);
      if (selectedTask?.id === id) {
        setSelectedTask(null);
      }
    } catch (err) {
      alert("删除失败: " + (err instanceof Error ? err.message : "Unknown error"));
    }
  };

  return (
    <div className="p-8">
      <div className="mb-8">
        <h1 className="text-3xl font-bold text-slate-900">任务日志</h1>
        <p className="text-slate-600 mt-2">查看文件处理历史和状态</p>
      </div>

      <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
        {/* Task List */}
        <div className={selectedTask ? "lg:col-span-2" : "lg:col-span-3"}>
          <Card className="p-6">
            {/* Filters */}
            <div className="flex items-center justify-between mb-6">
              <div className="flex items-center gap-4">
                <span className="text-sm font-medium">状态筛选:</span>
                <Select value={statusFilter} onValueChange={setStatusFilter}>
                  <SelectTrigger className="w-[180px]">
                    <SelectValue placeholder="全部" />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value="">全部</SelectItem>
                    <SelectItem value="pending">等待中</SelectItem>
                    <SelectItem value="processing">处理中</SelectItem>
                    <SelectItem value="completed">已完成</SelectItem>
                    <SelectItem value="failed">失败</SelectItem>
                  </SelectContent>
                </Select>
              </div>

              <Button
                variant="outline"
                size="sm"
                onClick={refreshTasks}
                disabled={loading}
              >
                <RefreshCw className={`h-4 w-4 mr-2 ${loading ? "animate-spin" : ""}`} />
                刷新
              </Button>
            </div>

            {/* Error State */}
            {error && (
              <div className="p-4 mb-4 bg-red-50 border border-red-200 rounded-md">
                <p className="text-red-700">{error}</p>
              </div>
            )}

            {/* Loading State */}
            {loading && tasks.length === 0 && (
              <div className="flex items-center justify-center py-12">
                <RefreshCw className="h-8 w-8 animate-spin text-slate-400" />
              </div>
            )}

            {/* Empty State */}
            {!loading && tasks.length === 0 && (
              <div className="flex items-center justify-center py-12">
                <p className="text-slate-500">暂无任务记录</p>
              </div>
            )}

            {/* Task Table */}
            {tasks.length > 0 && (
              <div className="border rounded-lg overflow-hidden">
                <Table>
                  <TableHeader>
                    <TableRow>
                      <TableHead>文件名</TableHead>
                      <TableHead>类型</TableHead>
                      <TableHead>状态</TableHead>
                      <TableHead>创建时间</TableHead>
                      <TableHead>时长</TableHead>
                      <TableHead className="text-right">操作</TableHead>
                    </TableRow>
                  </TableHeader>
                  <TableBody>
                    {tasks.map((task) => (
                      <TableRow
                        key={task.id}
                        className={`cursor-pointer ${
                          selectedTask?.id === task.id ? "bg-slate-100" : ""
                        }`}
                        onClick={() => setSelectedTask(task)}
                      >
                        <TableCell className="font-medium max-w-xs truncate">
                          {task.file_name}
                        </TableCell>
                        <TableCell>
                          <span className="uppercase text-xs font-mono">
                            {task.file_type}
                          </span>
                        </TableCell>
                        <TableCell>{getStatusBadge(task.status)}</TableCell>
                        <TableCell className="text-sm">
                          {formatDateTime(task.created_at)}
                        </TableCell>
                        <TableCell className="text-sm">
                          {task.duration_ms ? formatDuration(task.duration_ms) : "-"}
                        </TableCell>
                        <TableCell className="text-right">
                          <div className="flex items-center justify-end gap-2">
                            <Button
                              variant="ghost"
                              size="sm"
                              onClick={(e) => {
                                e.stopPropagation();
                                setSelectedTask(task);
                              }}
                            >
                              <Eye className="h-4 w-4" />
                            </Button>
                            <Button
                              variant="ghost"
                              size="sm"
                              onClick={(e) => handleDelete(task.id, e)}
                            >
                              <X className="h-4 w-4" />
                            </Button>
                          </div>
                        </TableCell>
                      </TableRow>
                    ))}
                  </TableBody>
                </Table>
              </div>
            )}
          </Card>
        </div>

        {/* Task Detail Panel */}
        {selectedTask && (
          <div className="lg:col-span-1">
            <Card className="p-6 sticky top-8">
              <div className="flex items-center justify-between mb-4">
                <h2 className="text-xl font-semibold">任务详情</h2>
                <Button
                  variant="ghost"
                  size="sm"
                  onClick={() => setSelectedTask(null)}
                >
                  <X className="h-4 w-4" />
                </Button>
              </div>
              <TaskDetail task={selectedTask} />
            </Card>
          </div>
        )}
      </div>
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
