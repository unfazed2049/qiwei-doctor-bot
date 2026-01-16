// Settings types
export interface Settings {
  wechat_path: string;
  backup_path: string;
  retention_days: number;
  bailian_base_url: string;
  bailian_api_key: string;
  feishu_app_id: string;
  feishu_app_secret: string;
  feishu_app_token: string;
  feishu_table_id: string;
}

// Task types
export interface Task {
  id: string;
  file_name: string;
  file_path: string;
  file_type: string;
  status: "pending" | "processing" | "completed" | "failed";
  error_message?: string;
  extracted_data?: string;
  feishu_record_id?: string;
  created_at: string;
  started_at?: string;
  completed_at?: string;
  duration_ms?: number;
}

// Extracted data structure
export interface ExtractedData {
  姓名: string;
  工作单位: string;
  科室: string;
  职称: string;
  职务类别: string;
  身份证: string;
  银行卡号: string;
  银行类型: string;
  电话号码: string;
}
