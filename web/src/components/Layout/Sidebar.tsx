import { NavLink } from 'react-router-dom';
import { Home, Upload, MessageSquare, BrainCircuit } from 'lucide-react';

import clsx from 'clsx';
import styles from './Layout.module.css';

const NAV_ITEMS = [
  { path: '/', label: '首页', icon: Home },
  { path: '/resume/upload', label: '简历优化', icon: Upload },
  { path: '/interview/new', label: '模拟面试', icon: MessageSquare },
  // { path: '/reports', label: '面试报告', icon: FileText }, // Future
  // { path: '/experience', label: '面经浏览', icon: BrainCircuit }, // Phase 3
];

export default function Sidebar() {
  return (
    <aside className={styles.sidebar}>
      <div className={styles['logo-container']}>
        <BrainCircuit size={28} color="#3b82f6" />
        <span className={styles['logo-text']}>AI 求职助手</span>
      </div>
      
      <nav className={styles.nav}>
        {NAV_ITEMS.map((item) => (
          <NavLink
            key={item.path}
            to={item.path}
            className={({ isActive }) => clsx(styles['nav-item'], isActive && styles.active)}
          >
            <item.icon size={20} />
            <span>{item.label}</span>
          </NavLink>
        ))}
      </nav>
      
      <div style={{ padding: '1rem', fontSize: '0.875rem', color: '#64748b', textAlign: 'center' }}>
        v0.1.0 Beta
      </div>
    </aside>
  );
}
