import { useState, useRef } from 'react';
import type { ChangeEvent, DragEvent } from 'react';
import { Upload, FileText, X, AlertCircle } from 'lucide-react';
import clsx from 'clsx';
import styles from './ResumeUploader.module.css';

interface ResumeUploaderProps {
  onUpload?: (file: File) => void;
  acceptedFileTypes?: string[];
  maxSizeMB?: number;
}

export default function ResumeUploader({ 
  onUpload, 
  acceptedFileTypes = ['.pdf', '.docx', '.md'],
  maxSizeMB = 10 
}: ResumeUploaderProps) {
  const [dragActive, setDragActive] = useState(false);
  const [file, setFile] = useState<File | null>(null);
  const [error, setError] = useState<string | null>(null);
  const inputRef = useRef<HTMLInputElement>(null);

  const handleDrag = (e: DragEvent) => {
    e.preventDefault();
    e.stopPropagation();
    if (e.type === 'dragenter' || e.type === 'dragover') {
      setDragActive(true);
    } else if (e.type === 'dragleave') {
      setDragActive(false);
    }
  };

  const validateFile = (file: File): boolean => {
    setError(null);
    
    // 检查文件类型
    const fileExtension = '.' + file.name.split('.').pop()?.toLowerCase();
    if (!acceptedFileTypes.includes(fileExtension)) {
      setError(`不支持的文件类型，请上传 ${acceptedFileTypes.join(', ')} 格式`);
      return false;
    }

    // 检查文件大小
    if (file.size > maxSizeMB * 1024 * 1024) {
      setError(`文件大小超过 ${maxSizeMB}MB 限制`);
      return false;
    }

    return true;
  };

  const handleDrop = (e: DragEvent) => {
    e.preventDefault();
    e.stopPropagation();
    setDragActive(false);

    if (e.dataTransfer.files && e.dataTransfer.files[0]) {
      const droppedFile = e.dataTransfer.files[0];
      if (validateFile(droppedFile)) {
        setFile(droppedFile);
        onUpload?.(droppedFile);
      }
    }
  };

  const handleChange = (e: ChangeEvent<HTMLInputElement>) => {
    e.preventDefault();
    if (e.target.files && e.target.files[0]) {
      const selectedFile = e.target.files[0];
      if (validateFile(selectedFile)) {
        setFile(selectedFile);
        onUpload?.(selectedFile);
      }
    }
  };

  const removeFile = () => {
    setFile(null);
    setError(null);
    if (inputRef.current) {
      inputRef.current.value = '';
    }
  };

  const onButtonClick = () => {
    inputRef.current?.click();
  };

  return (
    <div className={styles.container}>
      {!file ? (
        <div 
          className={clsx(styles['upload-area'], dragActive && styles.active)}
          onDragEnter={handleDrag}
          onDragLeave={handleDrag}
          onDragOver={handleDrag}
          onDrop={handleDrop}
          onClick={onButtonClick}
        >
          <input
            ref={inputRef}
            type="file"
            accept={acceptedFileTypes.join(',')}
            onChange={handleChange}
            style={{ display: 'none' }}
          />
          <Upload className={styles.icon} />
          <h3 className={styles.title}>上传你的简历</h3>
          <p className={styles.subtitle}>
            拖拽文件到此处，或点击选择文件
          </p>
          <p style={{ fontSize: '0.875rem', color: '#94a3b8' }}>
            支持 PDF、DOCX、Markdown 格式（最大 {maxSizeMB}MB）
          </p>
          {error && (
            <div className={styles['error-message']}>
              <AlertCircle size={16} />
              <span>{error}</span>
            </div>
          )}
        </div>
      ) : (
        <div className={styles['file-list']}>
          <div className={styles['file-item']}>
            <FileText size={24} color="#2563eb" />
            <div className={styles['file-info']}>
              <div className={styles['file-name']}>{file.name}</div>
              <div className={styles['file-size']}>{(file.size / 1024 / 1024).toFixed(2)} MB</div>
            </div>
            <button className={styles['remove-btn']} onClick={removeFile}>
              <X size={20} />
            </button>
          </div>
          {/* 后续添加上传进度或分析状态 */}
        </div>
      )}
    </div>
  );
}
