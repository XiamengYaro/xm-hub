import { useState, type FormEvent } from 'react';
import { Eye, EyeOff, Lock, Server, Sparkles } from 'lucide-react';
import { api } from '../../api/client';
import { useAppStore } from '../../stores/useAppStore';

interface AuthScreenProps {
  initialized: boolean;
}

export function AuthScreen({ initialized }: AuthScreenProps) {
  const setAuthenticated = useAppStore((s) => s.setAuthenticated);

  const [username, setUsername] = useState(initialized ? '' : 'admin');
  const [password, setPassword] = useState('');
  const [confirmPwd, setConfirmPwd] = useState('');
  const [showPwd, setShowPwd] = useState(false);
  const [submitting, setSubmitting] = useState(false);
  const [error, setError] = useState('');

  const handleSubmit = async (e: FormEvent) => {
    e.preventDefault();
    setError('');
    if (!initialized && password !== confirmPwd) {
      setError('两次输入的密码不一致');
      return;
    }
    setSubmitting(true);
    try {
      if (initialized) {
        await api.login(username, password);
      } else {
        await api.setup(username, password);
      }
      setAuthenticated(true);
    } catch (err) {
      setError((err as Error).message || '请求失败');
    } finally {
      setSubmitting(false);
    }
  };

  return (
    <div className="relative z-10 min-h-screen flex items-center justify-center p-4">
      <div className="glass-panel w-full max-w-md p-8">
        <div className="flex items-center gap-3 mb-6">
          <div className="w-11 h-11 rounded-2xl bg-sky-500/20 border border-sky-400/30 flex items-center justify-center text-sky-400">
            {initialized ? <Lock size={22} /> : <Sparkles size={22} />}
          </div>
          <div>
            <h1 className="text-xl font-semibold tracking-tight">XM-Hub</h1>
            <p className="text-xs text-[var(--text-secondary)]">
              {initialized ? '请登录以访问您的 NAS 与多主机控制台' : '首次初始化 · 创建唯一管理员账号'}
            </p>
          </div>
        </div>

        {error && (
          <div className="mb-4 px-3.5 py-2.5 rounded-xl bg-rose-500/15 border border-rose-500/30 text-rose-300 text-xs">
            {error}
          </div>
        )}

        <form onSubmit={handleSubmit} className="space-y-4">
          <div>
            <label className="block text-xs font-medium text-[var(--text-secondary)] mb-1.5">管理员用户名</label>
            <input
              type="text"
              required
              minLength={2}
              value={username}
              onChange={(e) => setUsername(e.target.value)}
              placeholder="admin"
              className="w-full px-3.5 py-2.5 rounded-xl text-sm bg-[var(--input-bg)] border border-[var(--card-border)] focus:outline-none focus:border-sky-400/70"
            />
          </div>

          <div>
            <label className="block text-xs font-medium text-[var(--text-secondary)] mb-1.5">密码</label>
            <div className="relative">
              <input
                type={showPwd ? 'text' : 'password'}
                required
                minLength={4}
                value={password}
                onChange={(e) => setPassword(e.target.value)}
                placeholder="至少 4 位字符"
                className="w-full px-3.5 py-2.5 pr-10 rounded-xl text-sm bg-[var(--input-bg)] border border-[var(--card-border)] focus:outline-none focus:border-sky-400/70"
              />
              <button
                type="button"
                onClick={() => setShowPwd((v) => !v)}
                className="absolute right-3 top-1/2 -translate-y-1/2 text-[var(--text-muted)] hover:text-[var(--text-primary)]"
              >
                {showPwd ? <EyeOff size={16} /> : <Eye size={16} />}
              </button>
            </div>
          </div>

          {!initialized && (
            <div>
              <label className="block text-xs font-medium text-[var(--text-secondary)] mb-1.5">确认密码</label>
              <input
                type={showPwd ? 'text' : 'password'}
                required
                minLength={4}
                value={confirmPwd}
                onChange={(e) => setConfirmPwd(e.target.value)}
                placeholder="再次输入密码"
                className="w-full px-3.5 py-2.5 rounded-xl text-sm bg-[var(--input-bg)] border border-[var(--card-border)] focus:outline-none focus:border-sky-400/70"
              />
            </div>
          )}

          <button
            type="submit"
            disabled={submitting}
            className="w-full py-2.5 rounded-xl font-medium text-sm bg-sky-500 hover:bg-sky-400 text-slate-950 transition disabled:opacity-60 cursor-pointer"
          >
            {submitting ? '处理中...' : initialized ? '登录控制台' : '完成初始化并进入'}
          </button>
        </form>

        <div className="mt-6 pt-4 border-t border-[var(--card-border)] flex items-center gap-2 text-[11px] text-[var(--text-muted)]">
          <Server size={13} />
          <span>如需免登交由内网或反代保护，可设置 XM_AUTH_MODE=none</span>
        </div>
      </div>
    </div>
  );
}
