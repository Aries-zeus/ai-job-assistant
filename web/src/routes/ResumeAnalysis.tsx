import ResumeScoreRadar from '@/components/RadarChart/ResumeScoreRadar';
import styles from '@/styles/ResumeAnalysis.module.css';

// 模拟数据
const MOCK_SCORES = {
  completeness: 85,
  depth: 70,
  quantification: 60,
  keywords: 90,
  readability: 80,
  total: 77
};

export default function ResumeAnalysis() {
  return (
    <div className="container">
      <h1 style={{ marginBottom: '1.5rem' }}>简历分析报告</h1>
      
      <div className={styles.grid}>
        <div className="card">
          <h2 style={{ fontSize: '1.25rem', marginBottom: '1rem', borderBottom: '1px solid var(--border-color)', paddingBottom: '0.5rem' }}>
            综合评分：<span style={{ color: 'var(--primary-color)', fontSize: '1.5rem' }}>{MOCK_SCORES.total}</span>
          </h2>
          <ResumeScoreRadar scores={MOCK_SCORES} />
        </div>
        
        <div className="card">
          <h2 style={{ fontSize: '1.25rem', marginBottom: '1rem' }}>优化建议</h2>
          <ul>
            <li style={{ marginBottom: '0.75rem' }}>在「项目经历」部分添加更多可量化的指标数据。</li>
            <li style={{ marginBottom: '0.75rem' }}>详细描述「电商系统」项目中遇到的技术挑战和解决方案。</li>
            <li>使用更有力的动词来描述你的工作成果。</li>
          </ul>
        </div>
      </div>
    </div>
  );
}
