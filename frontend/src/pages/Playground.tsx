import { useState, useCallback } from "react";
import { FileUploader } from "@/components/playground/FileUploader";
import { ResultDisplay } from "@/components/playground/ResultDisplay";
import { ProcessFileForPlayground } from "../../wailsjs/go/main/App";
import type { ExtractedData } from "@/types";

interface PlaygroundResult {
  status: string;
  message?: string;
  data?: ExtractedData;
  error?: string;
}

export function Playground() {
  const [result, setResult] = useState<PlaygroundResult | null>(null);
  const [loading, setLoading] = useState(false);

  const handleFileSelect = useCallback(async (file: File) => {
    setLoading(true);
    setResult(null);

    try {
      // In a real Wails app, we would pass the file path
      // For now, we'll use a placeholder
      // const filePath = await SaveFileTemporarily(file);
      
      // Simulate processing delay
      await new Promise((resolve) => setTimeout(resolve, 2000));

      const response = await ProcessFileForPlayground(file.name);
      
      setResult({
        status: response.status as string,
        message: response.message as string,
        data: response.data as ExtractedData,
      });
    } catch (err) {
      console.error("Error processing file:", err);
      setResult({
        status: "error",
        error: err instanceof Error ? err.message : "处理文件时发生错误",
      });
    } finally {
      setLoading(false);
    }
  }, []);

  return (
    <div className="p-8">
      <div className="mb-8">
        <h1 className="text-3xl font-bold text-slate-900">测试工具</h1>
        <p className="text-slate-600 mt-2">上传文件测试 AI 识别功能</p>
      </div>

      <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
        {/* Left Panel - File Upload */}
        <div>
          <FileUploader onFileSelect={handleFileSelect} loading={loading} />
        </div>

        {/* Right Panel - Result Display */}
        <div>
          <ResultDisplay result={result} loading={loading} />
        </div>
      </div>

      {/* Instructions */}
      <div className="mt-8 bg-slate-50 rounded-lg p-6">
        <h3 className="text-lg font-semibold mb-3">使用说明</h3>
        <ul className="space-y-2 text-slate-700">
          <li className="flex items-start">
            <span className="mr-2">1.</span>
            <span>选择或拖拽一个文件到上传区域（支持 PDF、Word、PPT、ZIP、RAR）</span>
          </li>
          <li className="flex items-start">
            <span className="mr-2">2.</span>
            <span>点击"开始处理"按钮，系统会自动提取医生信息</span>
          </li>
          <li className="flex items-start">
            <span className="mr-2">3.</span>
            <span>查看右侧的识别结果，核对信息准确性</span>
          </li>
          <li className="flex items-start">
            <span className="mr-2">4.</span>
            <span>测试模式下的数据不会保存到数据库或同步到飞书</span>
          </li>
        </ul>
      </div>
    </div>
  );
}
