import { useNavigate } from 'react-router-dom';
import ResumeUploader from '@/components/ResumeUploader/ResumeUploader';

export default function ResumeUpload() {
  const navigate = useNavigate();

  const handleUpload = (file: File) => {
    console.log('已选择文件:', file);
    // TODO: 接入实际上传 API
    // 模拟跳转到分析结果页
    setTimeout(() => {
      navigate('/resume/mock-id/analysis');
    }, 1500);
  };

  return (
    <div className="container">
      <h1 style={{ fontSize: '2rem', marginBottom: '2rem' }}>简历优化</h1>
      <ResumeUploader onUpload={handleUpload} />
    </div>
  );
}
