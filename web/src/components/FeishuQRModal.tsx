import { useState, useEffect, useRef } from 'react';
import QRCode from 'qrcode';
import { Loader2 } from 'lucide-react';
import { api } from '../lib/api';

type OnboardState = 'idle' | 'loading' | 'scanning' | 'polling' | 'success' | 'error';

interface OnboardResult {
  appId: string;
  appSecret: string;
  permissionsApplied: boolean;
  permissionError?: string;
}

interface FeishuQRModalProps {
  onClose: () => void;
  onSuccess: (result: OnboardResult) => void;
}

export default function FeishuQRModal({ onClose, onSuccess }: FeishuQRModalProps) {
  const [state, setState] = useState<OnboardState>('idle');
  const [qrDataUrl, setQrDataUrl] = useState('');
  const [error, setError] = useState('');
  const [permStatus, setPermStatus] = useState<string>('');
  const pollTimerRef = useRef<ReturnType<typeof setInterval> | null>(null);
  const mountedRef = useRef(true);
  const deviceCodeRef = useRef<string>('');

  // 清理
  useEffect(() => {
    mountedRef.current = true;
    return () => {
      mountedRef.current = false;
      if (pollTimerRef.current) clearInterval(pollTimerRef.current);
    };
  }, []);

  // 启动扫码流程（入口）
  useEffect(() => {
    let cancelled = false;
    const run = async () => {
      setState('loading');
      setError('');
      setPermStatus('');
      try {
        const data = await api.fsOnboardStart('feishu');
        if (cancelled || !mountedRef.current) return;

        if (!data.device_code || !data.verification_uri) {
          setError(data.error || '启动扫码流程失败，请重试');
          setState('error');
          return;
        }

        deviceCodeRef.current = data.device_code;
        const url = await QRCode.toDataURL(data.verification_uri, {
          width: 200,
          margin: 2,
          color: { dark: '#000000', light: '#ffffff' },
        });
        if (cancelled || !mountedRef.current) return;

        setQrDataUrl(url);
        setState('scanning');

        // 等待 2 秒后开始轮询
        setTimeout(() => {
          if (!mountedRef.current || cancelled) return;
          setState('polling');
          pollLoop(deviceCodeRef.current);
        }, 2000);

      } catch (e: unknown) {
        if (!mountedRef.current || cancelled) return;
        setError(String(e));
        setState('error');
      }
    };
    run();
    return () => { cancelled = true; };
  // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []); // 只在挂载时运行一次

  // 轮询循环
  const pollLoop = (deviceCode: string) => {
    if (pollTimerRef.current) clearInterval(pollTimerRef.current);
    let attempts = 0;
    const maxAttempts = 60;

    pollTimerRef.current = setInterval(async () => {
      if (!mountedRef.current) {
        if (pollTimerRef.current) clearInterval(pollTimerRef.current);
        return;
      }

      attempts++;
      if (attempts > maxAttempts) {
        if (pollTimerRef.current) clearInterval(pollTimerRef.current);
        setError('扫码超时，请重试');
        setState('error');
        return;
      }

      try {
        const data = await api.fsOnboardPoll(deviceCode, 'feishu');
        if (!mountedRef.current) return;

        if (data.app_id && data.app_secret) {
          if (pollTimerRef.current) clearInterval(pollTimerRef.current);

          const permApplied = data.permissions_applied === true;
          const permErr = data.permission_error || '';

          if (permApplied) {
            setPermStatus('✅ 消息权限验证通过');
          } else if (permErr) {
            setPermStatus('⚠️ 凭证已保存，权限验证：' + permErr);
          } else {
            setPermStatus('✅ 凭证已自动保存到配置文件');
          }

          setState('success');
          onSuccess({
            appId: data.app_id,
            appSecret: data.app_secret,
            permissionsApplied: permApplied,
            permissionError: permErr || undefined,
          });
          return;
        }

        const status = data.status || data.error || '';
        if (status === 'expired_token' || status === 'access_denied') {
          if (pollTimerRef.current) clearInterval(pollTimerRef.current);
          setError(status === 'access_denied' ? '授权被拒绝' : '二维码已过期，请重试');
          setState('error');
        }
      } catch {
        // 网络错误，继续轮询
      }
    }, 5000);
  };

  return (
    <div
      style={{
        position: 'fixed',
        inset: 0,
        zIndex: 9999,
        display: 'flex',
        alignItems: 'center',
        justifyContent: 'center',
        background: 'rgba(0,0,0,0.5)',
      }}
      onClick={(e) => { if (e.target === e.currentTarget) onClose(); }}
    >
      <div
        style={{
          background: 'var(--card-bg, white)',
          borderRadius: 12,
          padding: 24,
          width: 360,
          maxWidth: '90vw',
          position: 'relative',
          boxShadow: '0 20px 60px rgba(0,0,0,0.3)',
        }}
      >
        <button
          onClick={onClose}
          style={{
            position: 'absolute',
            top: 8,
            right: 12,
            background: 'none',
            border: 'none',
            fontSize: 18,
            cursor: 'pointer',
            color: 'var(--text3, #9ca3af)',
            lineHeight: 1,
          }}
        >
          ×
        </button>

        <div style={{ textAlign: 'center', marginBottom: 16 }}>
          <div style={{ fontWeight: 600, fontSize: 15, marginBottom: 4, color: 'var(--text1, #111827)' }}>
            创建飞书机器人
          </div>
          <div style={{ fontSize: 12, color: 'var(--text3, #9ca3af)' }}>
            用飞书 App 扫码自动创建（1分钟完成）
          </div>
        </div>

        {state === 'loading' && (
          <div style={{ textAlign: 'center', padding: '40px 0' }}>
            <Loader2 size={28} style={{ margin: '0 auto', animation: 'spin 1s linear infinite', color: '#6b7280' }} />
            <div style={{ marginTop: 12, fontSize: 13, color: 'var(--text3, #9ca3af)' }}>正在连接飞书...</div>
          </div>
        )}

        {(state === 'scanning' || state === 'polling') && qrDataUrl && (
          <div style={{ textAlign: 'center' }}>
            <div style={{ background: 'white', padding: 16, borderRadius: 8, display: 'inline-block', marginBottom: 12 }}>
              <img src={qrDataUrl} alt="QR Code" style={{ width: 200, height: 200, display: 'block' }} />
            </div>
            <div style={{ fontSize: 12, color: 'var(--text3, #9ca3af)', marginBottom: 8 }}>
              {state === 'scanning' ? '打开飞书 App → 扫一扫' : '已扫码，请在飞书 App 内确认授权'}
            </div>
            {state === 'polling' && (
              <div style={{ fontSize: 11, color: 'var(--text3, #9ca3af)' }}>
                等待授权结果...
                <Loader2 size={12} style={{ display: 'inline', animation: 'spin 1s linear infinite', marginLeft: 4 }} />
              </div>
            )}
            {permStatus && (
              <div style={{ fontSize: 11, color: 'var(--text2, #374151)', marginTop: 8 }}>{permStatus}</div>
            )}
          </div>
        )}

        {state === 'success' && (
          <div style={{ textAlign: 'center', padding: '20px 0' }}>
            <div style={{ fontSize: 40, marginBottom: 12 }}>🎉</div>
            <div style={{ fontWeight: 600, color: '#059669', marginBottom: 8 }}>机器人创建成功！</div>
            {permStatus && (
              <div style={{ fontSize: 13, color: 'var(--text2, #374151)', marginBottom: 8 }}>{permStatus}</div>
            )}
            <div style={{ fontSize: 12, color: 'var(--text3, #9ca3af)' }}>
              配置已自动保存，请重启 Gateway 使配置生效
            </div>
          </div>
        )}

        {state === 'error' && (
          <div style={{ textAlign: 'center', padding: '20px 0' }}>
            <div style={{ color: '#ef4444', fontSize: 13, marginBottom: 12 }}>{error}</div>
            <button
              onClick={() => {
                setError('');
                setState('idle');
              }}
              style={{
                background: '#6b7280',
                color: 'white',
                border: 'none',
                borderRadius: 6,
                padding: '6px 16px',
                fontSize: 13,
                cursor: 'pointer',
              }}
            >
              重试
            </button>
          </div>
        )}
      </div>
    </div>
  );
}
