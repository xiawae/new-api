import React from 'react';
import { useTranslation } from 'react-i18next';
import { Card } from '@douyinfe/semi-ui';

/**
 * AdaCode: Key 管理顶部统计卡片
 * 数据先用 mock，阶段 B 接后端 /api/user/self/dashboard 替换
 */
const StatsCards = ({ stats }) => {
  const { t } = useTranslation();

  // mock 数据兜底
  const data = stats || {
    total_keys: 0,
    active_keys: 0,
    today_calls: 0,
    month_cost: 0,
  };

  const items = [
    {
      title: t('Key 总数'),
      value: data.total_keys,
      subtitle: t('所有可见 Key 数量'),
    },
    {
      title: t('活跃 Key'),
      value: data.active_keys,
      subtitle: t('最近 7 天有调用'),
    },
    {
      title: t('今日调用'),
      value: data.today_calls,
      subtitle: t('今日累计请求'),
    },
    {
      title: t('本月费用'),
      value: `$${Number(data.month_cost || 0).toFixed(2)}`,
      subtitle: t('截至当前账期消费'),
    },
  ];

  return (
    <div className='grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4 mb-4'>
      {items.map((item) => (
        <Card
          key={item.title}
          className='!rounded-2xl shadow-sm border-0'
          bodyStyle={{ padding: '20px 24px' }}
        >
          <div className='text-sm text-gray-600 dark:text-gray-300 font-medium'>
            {item.title}
          </div>
          <div className='text-3xl font-bold text-gray-900 dark:text-gray-100 my-2'>
            {item.value}
          </div>
          <div className='text-xs text-gray-500 dark:text-gray-400'>
            {item.subtitle}
          </div>
        </Card>
      ))}
    </div>
  );
};

export default StatsCards;
