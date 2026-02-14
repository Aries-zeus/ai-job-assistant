export default function Home() {
  return (
    <div className="container">
      <h1 style={{ fontSize: '2rem', marginBottom: '1rem' }}>欢迎使用 AI 求职助手</h1>
      <p style={{ color: 'var(--text-secondary)' }}>
        上传简历开始智能分析，或发起一场模拟面试吧。
      </p>
      
      <div style={{ 
        display: 'grid', 
        gridTemplateColumns: 'repeat(auto-fit, minmax(300px, 1fr))', 
        gap: '1.5rem',
        marginTop: '2rem'
      }}>
        <div className="card">
          <h2 style={{ fontSize: '1.25rem', marginBottom: '0.5rem' }}>简历优化</h2>
          <p style={{ color: 'var(--text-secondary)', marginBottom: '1rem' }}>
            上传你的简历，AI 将从多个维度进行深度分析并提供针对性优化建议。
          </p>
          <a href="/resume/upload" style={{ color: 'var(--primary-color)', fontWeight: 500 }}>去上传 &rarr;</a>
        </div>
        
        <div className="card">
          <h2 style={{ fontSize: '1.25rem', marginBottom: '0.5rem' }}>模拟面试</h2>
          <p style={{ color: 'var(--text-secondary)', marginBottom: '1rem' }}>
            根据你的简历和目标岗位，与 AI 面试官进行实战模拟。
          </p>
          <a href="/interview/new" style={{ color: 'var(--primary-color)', fontWeight: 500 }}>开始面试 &rarr;</a>
        </div>
      </div>
    </div>
  );
}
