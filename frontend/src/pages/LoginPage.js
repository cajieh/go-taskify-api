import React, { useState } from 'react';
import { Link, useNavigate, useLocation } from 'react-router-dom';
import { ArrowRight, Check, Clock3 } from 'lucide-react';
import { Brand } from '../components/NavigationMenu';
import { register, signIn } from '../services/api';

export default function LoginPage({ signup = false }) {
  const [error, setError] = useState('');
  const [busy, setBusy] = useState(false);
  const navigate = useNavigate();
  const { state } = useLocation();
  async function submit(e) {
    e.preventDefault();
    const body = Object.fromEntries(new FormData(e.currentTarget));
    setBusy(true);
    setError('');
    try {
      if (signup) {
        await register(body);
        navigate('/', { replace: true, state: { registered: true } });
      } else {
        await signIn(body);
        navigate('/tasks', { replace: true });
      }
    } catch (err) {
      setError(
        err.status === 401 ? 'Check your username and password.' : err.message,
      );
    } finally {
      setBusy(false);
    }
  }
  return (
    <div className="auth">
      <section className="intro">
        <Brand />
        <div className="pitch">
          <p className="eyebrow">Your workspace</p>
          <h1>
            Make room for
            <br />
            what matters.
          </h1>
          <div className="preview" aria-hidden="true">
            <div>
              <span className="tick">
                <Check />
              </span>
              <s>Review project notes</s>
            </div>
            <div>
              <span className="ring" />
              <strong>Plan the next sprint</strong>
              <span className="pill">
                <Clock3 /> Today
              </span>
            </div>
            <div>
              <span className="ring" />
              Share the agenda
            </div>
          </div>
        </div>
      </section>
      <section className="entry">
        <form onSubmit={submit} key={String(signup)}>
          <h1>{signup ? 'Create account' : 'Welcome back'}</h1>
          <p>
            {signup
              ? 'Set up your personal workspace.'
              : 'Sign in to your Taskify workspace.'}
          </p>
          {!signup && state?.registered && (
            <p role="status">Your account is ready. Sign in to continue.</p>
          )}
          <label>
            Username
            <input
              required
              name="username"
              autoComplete="username"
              maxLength="255"
            />
          </label>
          {signup && (
            <label>
              Email
              <input required type="email" name="email" autoComplete="email" />
            </label>
          )}
          <label>
            Password
            <input
              required
              type="password"
              name="password"
              autoComplete={signup ? 'new-password' : 'current-password'}
            />
          </label>
          {error && <p role="alert">{error}</p>}
          <button className="primary" disabled={busy}>
            {signup ? 'Create account' : 'Sign in'} <ArrowRight />
          </button>
          <p>
            {signup ? 'Have an account?' : 'New to Taskify?'}{' '}
            <Link onClick={() => setError('')} to={signup ? '/' : '/register'}>
              {signup ? 'Sign in' : 'Create account'}
            </Link>
          </p>
        </form>
      </section>
    </div>
  );
}
