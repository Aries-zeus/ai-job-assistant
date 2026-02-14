import ReactECharts from 'echarts-for-react';

interface ResumeScoreRadarProps {
  scores: {
    completeness: number;
    depth: number;
    quantification: number;
    keywords: number;
    readability: number;
  };
}

export default function ResumeScoreRadar({ scores }: ResumeScoreRadarProps) {
  const option = {
    title: {
      text: '简历能力模型'
    },
    tooltip: {
      trigger: 'axis'
    },
    radar: {
      indicator: [
        { name: '完整度', max: 100 },
        { name: '技术深度', max: 100 },
        { name: '量化指标', max: 100 },
        { name: '关键词匹配', max: 100 },
        { name: '可读性', max: 100 },
      ],
      radius: '65%',
      center: ['50%', '55%'],
    },
    series: [
      {
        name: '能力维度',
        type: 'radar',
        data: [
          {
            value: [
              scores.completeness,
              scores.depth,
              scores.quantification,
              scores.keywords,
              scores.readability,
            ],
            name: '当前评分',
            areaStyle: {
              color: 'rgba(37, 99, 235, 0.2)'
            },
            lineStyle: {
              color: '#2563eb'
            },
            itemStyle: {
              color: '#2563eb'
            }
          },
        ],
      },
    ],
  };

  return <ReactECharts option={option} style={{ height: '400px', width: '100%' }} />;
}
