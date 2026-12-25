import { Button, Card, Space, Tabs, Tag, Typography, message } from 'antd';
import { CopyOutlined, DesktopOutlined } from '@ant-design/icons';
import { useQuery } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';
import { HttpUtil } from '@/utils';

const { Text } = Typography;

interface Props {
  dnsIp?: string;
}

export default function SmartDnsDeviceGuidesCard({ dnsIp }: Props) {
  const { t, i18n } = useTranslation();
  const isFa = i18n.language.startsWith('fa');
  const [messageApi, contextHolder] = message.useMessage();

  const serverIpQuery = useQuery({
    queryKey: ['smart-dns-server-public-ipv4'],
    enabled: !dnsIp?.trim(),
    staleTime: 5 * 60 * 1000,
    queryFn: async () => {
      const res = await HttpUtil.get<{ publicIP?: { ipv4?: string } }>('/panel/api/server/status');
      return res.obj?.publicIP?.ipv4?.trim() || '';
    },
  });

  const effectiveIp =
    dnsIp?.trim() ||
    serverIpQuery.data ||
    (typeof window !== 'undefined' ? window.location.hostname : '') ||
    '<YOUR_SERVER_IP>';

  const mikrotikCmd = `/ip/dns set servers=${effectiveIp},1.1.1.1 allow-remote-requests=yes`;

  const copyText = async (value: string) => {
    try {
      await navigator.clipboard.writeText(value);
      messageApi.success(t('pages.smartDns.copied'));
    } catch {
      messageApi.error(t('pages.smartDns.copyFailed'));
    }
  };

  const renderSteps = (steps: string[]) => (
    <ol style={{ margin: 0, paddingInlineStart: 20, fontSize: 13, lineHeight: 1.9 }}>
      {steps.map((s, idx) => (
        <li key={idx}>{s}</li>
      ))}
    </ol>
  );

  const items = [
    {
      key: 'ps5',
      label: 'PS5 / PS4',
      children: renderSteps(
        isFa
          ? [
              'ابتدا با گوشیِ وصل به همان وای‌فای خانه، لینک جادویی «فعال‌سازی IP من» را یک بار باز کنید.',
              'در کنسول به Settings ← Network ← Settings ← Set Up Internet Connection بروید.',
              'روی شبکه خود دکمه Options را بزنید و وارد Advanced Settings شوید.',
              `گزینه DNS Settings را روی Manual بگذارید و Primary DNS را برابر ${effectiveIp} و Secondary DNS را برابر 1.1.1.1 قرار دهید.`,
              'ذخیره کرده و Test Internet Connection را بزنید.',
            ]
          : [
              'First open your 1-click "Activate My IP" Magic Link on a phone connected to the same home Wi-Fi.',
              'On PS5/PS4 open Settings → Network → Settings → Set Up Internet Connection.',
              'Press Options on your active network and select Advanced Settings.',
              `Set DNS Settings to Manual, Primary DNS to ${effectiveIp}, and Secondary DNS to 1.1.1.1.`,
              'Save and run Test Internet Connection.',
            ],
      ),
    },
    {
      key: 'xbox',
      label: 'Xbox',
      children: renderSteps(
        isFa
          ? [
              'ابتدا با گوشیِ وصل به وای‌فای خانه، لینک جادویی «فعال‌سازی IP من» را باز کنید.',
              'در Xbox به Settings ← General ← Network settings ← Advanced settings بروید.',
              'گزینه DNS settings را روی Manual قرار دهید.',
              `Primary IPv4 DNS را برابر ${effectiveIp} و Secondary IPv4 DNS را برابر 1.1.1.1 وارد کنید.`,
              'کنسول را یک بار Restart کنید.',
            ]
          : [
              'Open your "Activate My IP" Magic Link from the same home Wi-Fi.',
              'On Xbox open Settings → General → Network settings → Advanced settings.',
              'Select DNS settings → Manual.',
              `Set Primary IPv4 DNS to ${effectiveIp} and Secondary IPv4 DNS to 1.1.1.1.`,
              'Restart the console to flush cached DNS records.',
            ],
      ),
    },
    {
      key: 'switch',
      label: 'Nintendo Switch',
      children: renderSteps(
        isFa
          ? [
              'ابتدا با گوشیِ وصل به وای‌فای خانه، لینک جادویی را یک بار باز کنید.',
              'به System Settings ← Internet ← Internet Settings بروید و شبکه خود را انتخاب کنید.',
              'وارد Change Settings ← DNS Settings شوید و آن را روی Manual بگذارید.',
              `Primary DNS را ${effectiveIp} و Secondary DNS را 1.1.1.1 وارد کرده و Save کنید.`,
            ]
          : [
              'Open your "Activate My IP" Magic Link from the same home Wi-Fi.',
              'Go to System Settings → Internet → Internet Settings and select your network.',
              'Choose Change Settings → DNS Settings → Manual.',
              `Set Primary DNS to ${effectiveIp} and Secondary DNS to 1.1.1.1, then Save.`,
            ],
      ),
    },
    {
      key: 'pc',
      label: 'Windows / macOS',
      children: renderSteps(
        isFa
          ? [
              'ابتدا لینک جادویی «فعال‌سازی IP من» را روی همین سیستم باز کنید.',
              `در تنظیمات IPv4 کارت شبکه (Wi-Fi یا Ethernet)، آدرس Preferred DNS را ${effectiveIp} و Alternate DNS را 1.1.1.1 بگذارید.`,
              'در ویندوز دستور ipconfig /flushdns و در مک دستور sudo dscacheutil -flushcache را اجرا کنید.',
            ]
          : [
              'Open your "Activate My IP" Magic Link on this computer.',
              `In your Wi-Fi/Ethernet IPv4 settings, set Preferred DNS to ${effectiveIp} and Alternate DNS to 1.1.1.1.`,
              'Flush DNS cache (Windows: ipconfig /flushdns — macOS: sudo dscacheutil -flushcache).',
            ],
      ),
    },
    {
      key: 'tv',
      label: isFa ? 'تلویزیون هوشمند' : 'Smart TV',
      children: renderSteps(
        isFa
          ? [
              'ابتدا با گوشیِ وصل به همان وای‌فای، لینک جادویی را باز کنید.',
              'در تنظیمات شبکه تلویزیون (LG webOS / Samsung Tizen / Android TV) وارد بخش IP / DNS Settings شوید.',
              `تنظیم DNS را روی Manual بگذارید و مقدار ${effectiveIp} را وارد کنید.`,
              'تلویزیون را خاموش و روشن کنید تا اپ‌ها (Spotify / Netflix / Twitch) با DNS جدید باز شوند.',
            ]
          : [
              'Open your "Activate My IP" Magic Link on a phone connected to the same Wi-Fi.',
              'Open Network → IP / DNS Settings on your Smart TV (LG webOS / Samsung Tizen / Android TV).',
              `Switch DNS to Manual and enter ${effectiveIp}.`,
              'Power-cycle the TV so streaming apps pick up the new DNS immediately.',
            ],
      ),
    },
    {
      key: 'mikrotik',
      label: 'Home MikroTik',
      children: (
        <Space direction="vertical" style={{ width: '100%' }} size={8}>
          <Text type="secondary" style={{ fontSize: 12 }}>
            {t('pages.smartDns.deviceGuideMikrotikDesc')}
          </Text>
          <Space align="center" wrap>
            <code dir="ltr" style={{ fontSize: 12 }}>
              {mikrotikCmd}
            </code>
            <Button
              size="small"
              icon={<CopyOutlined aria-hidden />}
              onClick={() => void copyText(mikrotikCmd)}
            >
              {t('pages.smartDns.copyBtn')}
            </Button>
          </Space>
        </Space>
      ),
    },
  ];

  return (
    <Card
      size="small"
      title={
        <Space wrap>
          <DesktopOutlined aria-hidden />
          <span>{t('pages.smartDns.deviceGuidesTitle')}</span>
        </Space>
      }
      extra={
        <Space size={6}>
          <Tag color="blue" dir="ltr">
            Primary DNS: {effectiveIp}
          </Tag>
          <Button
            size="small"
            icon={<CopyOutlined aria-hidden />}
            onClick={() => void copyText(effectiveIp)}
          >
            {t('pages.smartDns.copyBtn')}
          </Button>
        </Space>
      }
    >
      {contextHolder}
      <Tabs size="small" tabBarGutter={20} items={items} />
    </Card>
  );
}
