/**
 * API Client that works with both Wails bindings and HTTP REST API
 * This allows development to continue even when Wails GUI is not available
 */

import { isWailsAvailable } from './wails';
import * as WailsApp from '../../wailsjs/go/main/App';
import type { config } from '../../wailsjs/go/models';
import { database } from '../../wailsjs/go/models';

const API_BASE_URL = 'http://localhost:8080/api';

// Type for Task from database model
export type Task = {
  id: string;
  file_name: string;
  file_path: string;
  file_type: string;
  status: 'pending' | 'processing' | 'completed' | 'failed';
  error_message?: string;
  extracted_data?: string;
  feishu_record_id?: string;
  created_at: string;
  started_at?: string;
  completed_at?: string;
  duration_ms?: number;
};

export type Settings = {
  wechat_path: string;
  backup_path: string;
  retention_days: number;
  bailian_base_url: string;
  bailian_api_key: string;
  feishu_app_id: string;
  feishu_app_secret: string;
  feishu_app_token: string;
  feishu_table_id: string;
};

/**
 * API Client Factory
 * Returns either Wails bindings or HTTP client based on availability
 */
class APIClient {
  private useWails: boolean;

  constructor() {
    this.useWails = isWailsAvailable();
    if (!this.useWails) {
      console.log('🌐 Using HTTP API client (localhost:8080)');
    } else {
      console.log('⚡ Using Wails bindings');
    }
  }

  async getTasks(status: string = ''): Promise<Task[]> {
    if (this.useWails) {
      const result = await WailsApp.GetTasks(status);
      return (result || []).map((t: database.TaskDTO) => ({
        ...t,
        status: t.status as Task['status'],
      }));
    } else {
      const response = await fetch(`${API_BASE_URL}/tasks?status=${status}`);
      if (!response.ok) throw new Error(`HTTP error! status: ${response.status}`);
      return await response.json();
    }
  }

  async getTask(id: string): Promise<Task | null> {
    if (this.useWails) {
      const result = await WailsApp.GetTask(id);
      return result ? {
        ...result,
        status: result.status as Task['status'],
      } : null;
    } else {
      const response = await fetch(`${API_BASE_URL}/tasks/${id}`);
      if (response.status === 404) return null;
      if (!response.ok) throw new Error(`HTTP error! status: ${response.status}`);
      return await response.json();
    }
  }

  async deleteTask(id: string): Promise<void> {
    if (this.useWails) {
      await WailsApp.DeleteTask(id);
    } else {
      const response = await fetch(`${API_BASE_URL}/tasks/${id}`, {
        method: 'DELETE',
      });
      if (!response.ok) throw new Error(`HTTP error! status: ${response.status}`);
    }
  }

  async getSettings(): Promise<Settings> {
    if (this.useWails) {
      return await WailsApp.GetSettings() as unknown as Settings;
    } else {
      const response = await fetch(`${API_BASE_URL}/settings`);
      if (!response.ok) throw new Error(`HTTP error! status: ${response.status}`);
      return await response.json();
    }
  }

  async saveSettings(settings: Settings): Promise<void> {
    if (this.useWails) {
      await WailsApp.SaveSettings(settings as unknown as config.Settings);
    } else {
      const response = await fetch(`${API_BASE_URL}/settings`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(settings),
      });
      if (!response.ok) throw new Error(`HTTP error! status: ${response.status}`);
    }
  }

  async runBackupNow(): Promise<void> {
    if (this.useWails) {
      await WailsApp.RunBackupNow();
    } else {
      const response = await fetch(`${API_BASE_URL}/backup/run`, {
        method: 'POST',
      });
      if (!response.ok) throw new Error(`HTTP error! status: ${response.status}`);
    }
  }

  async getCacheSize(): Promise<string> {
    if (this.useWails) {
      return await WailsApp.GetCacheSize();
    } else {
      const response = await fetch(`${API_BASE_URL}/cache/size`);
      if (!response.ok) throw new Error(`HTTP error! status: ${response.status}`);
      const data = await response.json();
      return this.formatBytes(data.size);
    }
  }

  async cleanupCache(): Promise<string> {
    if (this.useWails) {
      return await WailsApp.CleanupCache();
    } else {
      const response = await fetch(`${API_BASE_URL}/cache/cleanup`, {
        method: 'POST',
      });
      if (!response.ok) throw new Error(`HTTP error! status: ${response.status}`);
      const data = await response.json();
      return this.formatBytes(data.freed);
    }
  }

  async processFileForPlayground(filePath: string): Promise<any> {
    if (this.useWails) {
      return await WailsApp.ProcessFileForPlayground(filePath);
    } else {
      const response = await fetch(`${API_BASE_URL}/playground/process`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ filePath }),
      });
      if (!response.ok) throw new Error(`HTTP error! status: ${response.status}`);
      return await response.json();
    }
  }

  private formatBytes(bytes: number): string {
    const unit = 1024;
    if (bytes < unit) {
      return `${bytes} B`;
    }
    let div = unit;
    let exp = 0;
    for (let n = Math.floor(bytes / unit); n >= unit; n = Math.floor(n / unit)) {
      div *= unit;
      exp++;
    }
    return `${(bytes / div).toFixed(1)} ${'KMGTPE'[exp]}B`;
  }
}

// Export singleton instance
export const apiClient = new APIClient();
