import { useCallback, useState } from "react";
import { Card } from "@/components/ui/card";
import { Button } from "@/components/ui/button";
import { Upload, X, FileText } from "lucide-react";

interface FileUploaderProps {
  onFileSelect: (file: File) => void;
  loading?: boolean;
}

export function FileUploader({ onFileSelect, loading }: FileUploaderProps) {
  const [selectedFile, setSelectedFile] = useState<File | null>(null);
  const [dragActive, setDragActive] = useState(false);

  const handleDrag = useCallback((e: React.DragEvent) => {
    e.preventDefault();
    e.stopPropagation();
    if (e.type === "dragenter" || e.type === "dragover") {
      setDragActive(true);
    } else if (e.type === "dragleave") {
      setDragActive(false);
    }
  }, []);

  const handleDrop = useCallback(
    (e: React.DragEvent) => {
      e.preventDefault();
      e.stopPropagation();
      setDragActive(false);

      if (e.dataTransfer.files && e.dataTransfer.files[0]) {
        const file = e.dataTransfer.files[0];
        if (isValidFileType(file)) {
          setSelectedFile(file);
        } else {
          alert("不支持的文件类型。请上传 PDF、Word、PPT 或压缩包文件。");
        }
      }
    },
    []
  );

  const handleChange = useCallback((e: React.ChangeEvent<HTMLInputElement>) => {
    e.preventDefault();
    if (e.target.files && e.target.files[0]) {
      const file = e.target.files[0];
      if (isValidFileType(file)) {
        setSelectedFile(file);
      } else {
        alert("不支持的文件类型。请上传 PDF、Word、PPT 或压缩包文件。");
      }
    }
  }, []);

  const handleSubmit = useCallback(() => {
    if (selectedFile) {
      onFileSelect(selectedFile);
    }
  }, [selectedFile, onFileSelect]);

  const handleRemove = useCallback(() => {
    setSelectedFile(null);
  }, []);

  const isValidFileType = (file: File): boolean => {
    const validExtensions = [
      ".pdf",
      ".doc",
      ".docx",
      ".ppt",
      ".pptx",
      ".zip",
      ".rar",
    ];
    return validExtensions.some((ext) =>
      file.name.toLowerCase().endsWith(ext)
    );
  };

  return (
    <Card className="p-6">
      <h2 className="text-xl font-semibold mb-4">文件上传</h2>

      <div
        className={`relative border-2 border-dashed rounded-lg p-8 text-center transition-colors ${
          dragActive
            ? "border-blue-500 bg-blue-50"
            : "border-slate-300 bg-slate-50"
        }`}
        onDragEnter={handleDrag}
        onDragLeave={handleDrag}
        onDragOver={handleDrag}
        onDrop={handleDrop}
      >
        {selectedFile ? (
          <div className="space-y-4">
            <div className="flex items-center justify-center">
              <FileText className="h-16 w-16 text-blue-500" />
            </div>
            <div className="space-y-2">
              <p className="font-medium text-slate-900">{selectedFile.name}</p>
              <p className="text-sm text-slate-500">
                {(selectedFile.size / 1024 / 1024).toFixed(2)} MB
              </p>
            </div>
            <div className="flex items-center justify-center gap-3">
              <Button
                onClick={handleSubmit}
                disabled={loading}
                className="min-w-[120px]"
              >
                {loading ? "处理中..." : "开始处理"}
              </Button>
              <Button
                variant="outline"
                onClick={handleRemove}
                disabled={loading}
              >
                <X className="h-4 w-4 mr-2" />
                移除
              </Button>
            </div>
          </div>
        ) : (
          <div className="space-y-4">
            <div className="flex items-center justify-center">
              <Upload className="h-16 w-16 text-slate-400" />
            </div>
            <div className="space-y-2">
              <p className="text-lg font-medium text-slate-700">
                拖拽文件到此处，或点击选择文件
              </p>
              <p className="text-sm text-slate-500">
                支持 PDF、Word、PPT、ZIP、RAR 格式
              </p>
            </div>
            <div>
              <label htmlFor="file-upload">
                <Button variant="outline" className="cursor-pointer" asChild>
                  <span>选择文件</span>
                </Button>
              </label>
              <input
                id="file-upload"
                type="file"
                className="hidden"
                accept=".pdf,.doc,.docx,.ppt,.pptx,.zip,.rar"
                onChange={handleChange}
              />
            </div>
          </div>
        )}
      </div>

      <div className="mt-4 p-4 bg-blue-50 rounded-lg">
        <p className="text-sm text-blue-900">
          <strong>注意：</strong>
          测试模式下的处理结果不会保存到数据库，仅用于测试 AI 识别功能。
        </p>
      </div>
    </Card>
  );
}
