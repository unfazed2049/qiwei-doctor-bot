import { useState, useEffect, useCallback } from "react";
import { EventsOn, EventsOff } from "../../wailsjs/runtime/runtime";
import type { Task } from "@/types";
import { isWailsAvailable } from "@/lib/wails";
import { apiClient } from "@/lib/api-client";

export function useTasks(statusFilter: string = "", autoRefresh: boolean = true) {
  const [tasks, setTasks] = useState<Task[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const fetchTasks = useCallback(async () => {
    try {
      setLoading(true);
      setError(null);
      
      const tasks = await apiClient.getTasks(statusFilter);
      setTasks(tasks);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Failed to fetch tasks");
      console.error("Error fetching tasks:", err);
    } finally {
      setLoading(false);
    }
  }, [statusFilter]);

  useEffect(() => {
    fetchTasks();
  }, [fetchTasks]);

  useEffect(() => {
    if (!autoRefresh) return;

    // Polling every 5 seconds
    const interval = setInterval(() => {
      fetchTasks();
    }, 5000);

    return () => clearInterval(interval);
  }, [autoRefresh, fetchTasks]);

  useEffect(() => {
    // Listen for task updates from backend
    if (!isWailsAvailable()) {
      return;
    }
    
    const unsubscribe = EventsOn("task:update", (task: Task) => {
      setTasks((prev) => {
        const index = prev.findIndex((t) => t.id === task.id);
        if (index >= 0) {
          const newTasks = [...prev];
          newTasks[index] = task;
          return newTasks;
        }
        return [task, ...prev];
      });
    });

    return () => {
      EventsOff("task:update");
    };
  }, []);

  const refreshTasks = useCallback(() => {
    return fetchTasks();
  }, [fetchTasks]);

  const deleteTask = useCallback(async (id: string) => {
    try {
      await apiClient.deleteTask(id);
      setTasks((prev) => prev.filter((t) => t.id !== id));
    } catch (err) {
      console.error("Error deleting task:", err);
      throw err;
    }
  }, []);

  return {
    tasks,
    loading,
    error,
    refreshTasks,
    deleteTask,
  };
}

export function useTask(id: string) {
  const [task, setTask] = useState<Task | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const fetchTask = useCallback(async () => {
    if (!id) return;
    
    try {
      setLoading(true);
      setError(null);
      
      const task = await apiClient.getTask(id);
      setTask(task);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Failed to fetch task");
      console.error("Error fetching task:", err);
    } finally {
      setLoading(false);
    }
  }, [id]);

  useEffect(() => {
    fetchTask();
  }, [fetchTask]);

  return {
    task,
    loading,
    error,
    refreshTask: fetchTask,
  };
}
