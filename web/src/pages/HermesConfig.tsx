import { useEffect, useState } from 'react';
import { api } from '../lib/api';
import { SlidersHorizontal, Loader2, CheckCircle, XCircle } from 'lucide-react';
import { useI18n } from '../i18n';

export default function HermesConfig() {
  const { locale } = useI18n();
  const [cfg, setCfg] = useState<any>({});
  const [msg, setMsg] = useState('');
  const [err, setErr] = useState('');
  const [apiC, setApiC] = useState({ url: 'https://openrouter.ai/api/v1', key: '', type: 'openai' });
  const [models, setModels] = useState<any[]>([]);
  const [loadingM, setLoadingM] = useState(false);
  const [testing, setTesting] = useState(false);
  const [result, setResult] = useState<any>(null);

  useEffect(() => {
    api.getHermesStructuredConfig().then((r: any) => {
      if (r.ok) setCfg(r.config || {});
    });
  }, []);

  const update = (k: string, v: any) => {
    setCfg((p: any) => ({ ...p, model: { ...(p?.model || {}), [k]: v } }));
  };

  const save = async () => {
    const r: any = await api.updateHermesStructuredConfig(cfg);
    if (r.ok) setMsg(locale === 'zh-CN' ? '已保存' : 'Saved');
    else setErr(r.error || 'Failed');
  };

  const fetchModels = async () => {
    if (!apiC.url || !apiC.key) { setErr(locale === 'zh-CN' ? '请填写 API' : 'Fill API'); return; }
    setLoadingM(true);
    setErr('');
    try {
      const r: any = await api.listModels(apiC.url, apiC.key, apiC.type);
      if (r.ok) {
        setModels(r.models || []);
        if (!r.models?.length && r.error) setErr(String(r.error));
      } else {
        setErr(r.error || 'Failed');
      }
    } catch (e: any) { setErr(String(e)); }
    setLoadingM(false);
  };

  const testConn = async () => {
    if (!apiC.url || !apiC.key) { setErr(locale === 'zh-CN' ? '请填写 API' : 'Fill API'); return; }
    setTesting(true);
    setResult(null);
    setErr('');
    try {
      const r: any = await api.checkModelHealth(apiC.url, apiC.key, apiC.type, cfg.model?.name);
      if (r.ok) {
        if (r.healthy) setResult({ ok: true, msg: locale === 'zh-CN' ? '连接成功！' : 'Connected!', ms: r.latencyMs });
        else setResult({ ok: false, msg: r.error || 'Failed' });
      } else {
        setResult({ ok: false, msg: r.error || 'Failed' });
      }
    } catch (e: any) { setResult({ ok: false, msg: String(e) }); }
    setTesting(false);
  };

  return (
    <div className="space-y-6">
      <div className="bg-white dark:bg-gray-800 rounded-lg shadow p-6">
        <h2 className="text-lg font-semibold mb-4 flex items-center gap-2">
          <SlidersHorizontal className="w-5 h-5" />
          {locale === 'zh-CN' ? 'AI 模型配置' : 'AI Model Config'}
        </h2>
        {err && <div className="mb-4 p-3 bg-red-50 border border-red-200 rounded text-red-600 text-sm">{err}</div>}
        {msg && <div className="mb-4 p-3 bg-green-50 border border-green-200 rounded text-green-600 text-sm">{msg}</div>}
        {result && (
          <div className={`mb-4 p-3 rounded text-sm flex items-center gap-2 ${result.ok ? 'bg-green-50 text-green-600' : 'bg-red-50 text-red-600'}`}>
            {result.ok ? <CheckCircle className="w-4 h-4" /> : <XCircle className="w-4 h-4" />}
            {result.msg} {result.ms && `(${result.ms}ms)`}
          </div>
        )}
        <div className="space-y-4">
          <div>
            <label className="block text-sm font-medium mb-1">{locale === 'zh-CN' ? 'API 类型' : 'API Type'}</label>
            <select
              value={apiC.type}
              onChange={(e: any) => setApiC((p: any) => ({ ...p, type: e.target.value }))}
              className="w-full px-3 py-2 border rounded dark:bg-gray-700"
            >
              <option value="openai">OpenAI</option>
              <option value="anthropic">Anthropic</option>
              <option value="google-genai">Google Gemini</option>
            </select>
          </div>
          <div>
            <label className="block text-sm font-medium mb-1">{locale === 'zh-CN' ? 'API 地址' : 'API URL'}</label>
            <input
              type="text"
              value={apiC.url}
              onChange={(e: any) => setApiC((p: any) => ({ ...p, url: e.target.value }))}
              className="w-full px-3 py-2 border rounded dark:bg-gray-700"
            />
          </div>
          <div>
            <label className="block text-sm font-medium mb-1">{locale === 'zh-CN' ? 'API 密钥' : 'API Key'}</label>
            <input
              type="password"
              value={apiC.key}
              onChange={(e: any) => setApiC((p: any) => ({ ...p, key: e.target.value }))}
              className="w-full px-3 py-2 border rounded dark:bg-gray-700"
            />
          </div>
          <div className="flex gap-2">
            <button
              onClick={fetchModels}
              disabled={loadingM}
              className="flex items-center gap-2 px-4 py-2 bg-blue-500 text-white rounded hover:bg-blue-600 disabled:opacity-50"
            >
              {loadingM && <Loader2 className="w-4 h-4 animate-spin" />}
              {locale === 'zh-CN' ? '获取模型' : 'Fetch Models'}
            </button>
            <button
              onClick={testConn}
              disabled={testing}
              className="flex items-center gap-2 px-4 py-2 bg-green-500 text-white rounded hover:bg-green-600 disabled:opacity-50"
            >
              {testing && <Loader2 className="w-4 h-4 animate-spin" />}
              {locale === 'zh-CN' ? '测试连通' : 'Test Connection'}
            </button>
          </div>
          {models.length > 0 && (
            <div>
              <label className="block text-sm font-medium mb-1">{locale === 'zh-CN' ? '选择模型' : 'Select Model'}</label>
              <select
                onChange={(e: any) => {
                  update('name', e.target.value);
                  update('provider', apiC.type === 'anthropic' ? 'anthropic' : apiC.type === 'google-genai' ? 'google-genai' : apiC.url);
                }}
                value={cfg.model?.name || ''}
                className="w-full px-3 py-2 border rounded dark:bg-gray-700"
              >
                <option value="">-- {locale === 'zh-CN' ? '请选择' : 'Select'} --</option>
                {models.map((m: any) => (
                  <option key={m.id} value={m.id}>{m.id}</option>
                ))}
              </select>
            </div>
          )}
          <div className="flex justify-end pt-4 border-t">
            <button
              onClick={save}
              className="px-6 py-2 bg-blue-500 text-white rounded hover:bg-blue-600"
            >
              {locale === 'zh-CN' ? '保存配置' : 'Save Config'}
            </button>
          </div>
        </div>
      </div>
    </div>
  );
}
