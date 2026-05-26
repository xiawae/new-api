import React, { useEffect, useState } from 'react';
import { Skeleton } from '@douyinfe/semi-ui';
import { useTranslation } from 'react-i18next';
import { API, getTodayStartTimestamp, isAdmin } from '../../../helpers';

const formatNumber = (n) => {
  if (n == null) return '0';
  return new Intl.NumberFormat('en-US').format(n);
};

const StatCard = ({ title, value, subtitle, loading }) => (
  <div
    className='rounded-2xl p-5'
    style={{
      background: 'var(--semi-color-bg-1)',
      border: '1px solid var(--semi-color-border)',
    }}
  >
    <div className='text-sm' style={{ color: 'var(--semi-color-text-1)' }}>
      {title}
    </div>
    <div
      className='text-4xl font-semibold mt-2 mb-1 tabular-nums'
      style={{ color: 'var(--semi-color-text-0)' }}
    >
      {loading ? (
        <Skeleton.Title style={{ width: 96, height: 36, borderRadius: 6 }} />
      ) : (
        formatNumber(value)
      )}
    </div>
    <div className='text-xs' style={{ color: 'var(--semi-color-text-2)' }}>
      {subtitle}
    </div>
  </div>
);

const UsageLogsStatsCards = () => {
  const { t } = useTranslation();
  const [loading, setLoading] = useState(true);
  const [stats, setStats] = useState({ today: 0, avg7d: 0, total: 0 });

  useEffect(() => {
    let cancelled = false;
    const fetchStats = async () => {
      const isAdminUser = isAdmin();
      const base = isAdminUser ? '/api/log/' : '/api/log/self/';
      const todayStart = getTodayStartTimestamp();
      const weekStart = todayStart - 6 * 86400;

      const fetchCount = async (start) => {
        try {
          const res = await API.get(
            `${base}?p=1&page_size=1&type=2&start_timestamp=${start}&end_timestamp=0`,
          );
          if (res?.data?.success) {
            return res.data.data?.total || 0;
          }
        } catch (e) {
          // ignore
        }
        return 0;
      };

      const [today, week, total] = await Promise.all([
        fetchCount(todayStart),
        fetchCount(weekStart),
        fetchCount(0),
      ]);

      if (cancelled) return;
      setStats({
        today,
        avg7d: Math.round(week / 7),
        total,
      });
      setLoading(false);
    };

    fetchStats();
    return () => {
      cancelled = true;
    };
  }, []);

  return (
    <div className='grid grid-cols-1 md:grid-cols-3 gap-3 mb-4'>
      <StatCard
        title={t('今日调用')}
        value={stats.today}
        subtitle={t('当天成功请求总数')}
        loading={loading}
      />
      <StatCard
        title={t('平均调用')}
        value={stats.avg7d}
        subtitle={t('近7日日均请求')}
        loading={loading}
      />
      <StatCard
        title={t('总计调用')}
        value={stats.total}
        subtitle={t('历史总请求')}
        loading={loading}
      />
    </div>
  );
};

export default UsageLogsStatsCards;
