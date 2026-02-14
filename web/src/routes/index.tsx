import { createBrowserRouter } from 'react-router-dom';
import Layout from '@/components/Layout/Layout';
import Home from '@/routes/Home';
import ResumeUpload from '@/routes/ResumeUpload';
import ResumeAnalysis from '@/routes/ResumeAnalysis';
import InterviewNew from '@/routes/InterviewNew';

export const router = createBrowserRouter([
  {
    path: '/',
    element: <Layout />,
    children: [
      {
        index: true,
        element: <Home />,
      },
      {
        path: 'resume/upload',
        element: <ResumeUpload />,
      },
      {
        path: 'resume/:id/analysis',
        element: <ResumeAnalysis />,
      },
      {
        path: 'interview/new',
        element: <InterviewNew />,
      },
    ],
  },
]);
