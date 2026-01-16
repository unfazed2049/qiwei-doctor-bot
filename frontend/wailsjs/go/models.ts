export namespace config {
	
	export class Settings {
	    wechat_path: string;
	    backup_path: string;
	    retention_days: number;
	    bailian_base_url: string;
	    bailian_api_key: string;
	    feishu_app_id: string;
	    feishu_app_secret: string;
	    feishu_app_token: string;
	    feishu_table_id: string;
	
	    static createFrom(source: any = {}) {
	        return new Settings(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.wechat_path = source["wechat_path"];
	        this.backup_path = source["backup_path"];
	        this.retention_days = source["retention_days"];
	        this.bailian_base_url = source["bailian_base_url"];
	        this.bailian_api_key = source["bailian_api_key"];
	        this.feishu_app_id = source["feishu_app_id"];
	        this.feishu_app_secret = source["feishu_app_secret"];
	        this.feishu_app_token = source["feishu_app_token"];
	        this.feishu_table_id = source["feishu_table_id"];
	    }
	}

}

export namespace database {
	
	export class TaskDTO {
	    id: string;
	    file_name: string;
	    file_path: string;
	    file_type: string;
	    status: string;
	    error_message?: string;
	    extracted_data?: string;
	    feishu_record_id?: string;
	    created_at: string;
	    started_at?: string;
	    completed_at?: string;
	    duration_ms?: number;
	
	    static createFrom(source: any = {}) {
	        return new TaskDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.file_name = source["file_name"];
	        this.file_path = source["file_path"];
	        this.file_type = source["file_type"];
	        this.status = source["status"];
	        this.error_message = source["error_message"];
	        this.extracted_data = source["extracted_data"];
	        this.feishu_record_id = source["feishu_record_id"];
	        this.created_at = source["created_at"];
	        this.started_at = source["started_at"];
	        this.completed_at = source["completed_at"];
	        this.duration_ms = source["duration_ms"];
	    }
	}

}

