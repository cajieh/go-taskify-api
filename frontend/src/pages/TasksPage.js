import React, { useEffect, useState } from 'react';
import {
  ArrowDown,
  ArrowUp,
  ChevronLeft,
  ChevronRight,
  ListChecks,
  Plus,
} from 'lucide-react';
import { useUser } from '../context/UserContext';
import { api } from '../services/api';
import TaskCard, { TaskEditor } from '../components/TaskCard';

export default function TasksPage() {
  const { user } = useUser();
  const [owner, setOwner] = useState('');
  const [people, setPeople] = useState([]);
  const [tasks, setTasks] = useState([]);
  const [total, setTotal] = useState(0);
  const [page, setPage] = useState(1);
  const [size, setSize] = useState(10);
  const [sort, setSort] = useState('created_at');
  const [order, setOrder] = useState('desc');
  const [edit, setEdit] = useState(null);
  const [error, setError] = useState('');
  const [loading, setLoading] = useState(true);
  const [revision, reload] = useState(0);
  const [saving, setSaving] = useState(false);
  const pages = Math.max(1, Math.ceil(total / size));
  const canWrite = user.permissions.some(
    (p) => p.resource === 'task' && p.actions.includes('write'),
  );
  const canDelete =
    user.is_admin &&
    user.permissions.some(
      (p) => p.resource === 'task' && p.actions.includes('delete'),
    );
  const canList =
    user.is_admin &&
    user.permissions.some(
      (p) => p.resource === 'user' && p.actions.includes('read'),
    );
  useEffect(() => {
    if (canList)
      api('/users')
        .then(({ data }) => setPeople(data))
        .catch((e) => setError(e.message));
  }, [canList]);
  useEffect(() => {
    const ctl = new AbortController();
    setLoading(true);
    setError('');
    const path = owner ? '/users/' + owner + '/tasks' : '/tasks';
    const query = new URLSearchParams({ page, page_size: size, sort, order });
    api(path + '?' + query, 'GET', undefined, ctl.signal)
      .then((result) => {
        if (ctl.signal.aborted) return;
        setTotal(result.total);
        setTasks(result.data);
        if (page > 1 && result.data.length === 0)
          setPage(Math.max(1, Math.ceil(result.total / size)));
      })
      .catch((e) => {
        if (!ctl.signal.aborted) {
          setError(e.message);
          setTasks([]);
          setTotal(0);
        }
      })
      .finally(() => {
        if (!ctl.signal.aborted) setLoading(false);
      });
    return () => ctl.abort();
  }, [owner, page, size, sort, order, revision]);
  async function mutate(path, method, body) {
    setSaving(true);
    try {
      await api(path, method, body);
      reload((n) => n + 1);
    } finally {
      setSaving(false);
    }
  }
  async function save(task) {
    await mutate(
      edit.id ? '/tasks/' + edit.id : '/tasks',
      edit.id ? 'PUT' : 'POST',
      task,
    );
    if (!edit.id) {
      setPage(1);
      setSort('created_at');
      setOrder('desc');
      if (owner) setOwner(task.user_id || user.user_id);
    }
    setEdit(null);
  }
  async function change(task, remove = false) {
    if (remove && !window.confirm('Delete “' + task.title + '”?')) return;
    try {
      await mutate(
        '/tasks/' + task.id,
        remove ? 'DELETE' : 'PUT',
        remove ? undefined : { completed: !task.completed },
      );
    } catch (e) {
      setError(e.message);
    }
  }
  return (
    <>
      <header>
        <div>
          <p className="eyebrow">
            {user.is_admin ? 'Administration' : 'Workspace'}
          </p>
          <h1>
            {user.is_admin ? 'Team tasks' : 'My tasks'}{' '}
            <span className="count">{total}</span>
          </h1>
        </div>
        {canWrite && (
          <button className="primary" onClick={() => setEdit({})}>
            <Plus />
            New task
          </button>
        )}
      </header>
      <div className="toolbar">
        {canList && (
          <select
            aria-label="Filter owner"
            value={owner}
            onChange={(e) => {
              setOwner(e.target.value);
              setPage(1);
            }}
          >
            <option value="">All owners</option>
            {people.map((p) => (
              <option key={p.id} value={p.id}>
                {p.username}
              </option>
            ))}
          </select>
        )}
        <label>
          Sort by
          <select
            value={sort}
            onChange={(e) => {
              setSort(e.target.value);
              setPage(1);
            }}
          >
            {Object.entries({
              created_at: 'Created',
              updated_at: 'Updated',
              title: 'Title',
              due_date: 'Due date',
              priority: 'Priority',
              completed: 'Status',
            }).map(([field, label]) => (
              <option key={field} value={field}>
                {label}
              </option>
            ))}
          </select>
        </label>
        <button
          className="icon"
          aria-label={
            order === 'asc'
              ? 'Ascending, switch to descending'
              : 'Descending, switch to ascending'
          }
          onClick={() => {
            setOrder(order === 'asc' ? 'desc' : 'asc');
            setPage(1);
          }}
        >
          {order === 'desc' ? <ArrowDown /> : <ArrowUp />}
        </button>
      </div>
      {error && (
        <p role="alert">
          {error} <button onClick={() => reload((n) => n + 1)}>Retry</button>
        </p>
      )}
      <section className="panel" aria-label="Task list" aria-busy={loading}>
        {loading ? (
          <div className="empty" role="status">
            Loading tasks…
          </div>
        ) : tasks.length ? (
          tasks.map((task) => (
            <TaskCard
              key={task.id}
              task={task}
              owner={
                user.is_admin
                  ? people.find((p) => p.id === task.user_id)?.username ||
                    task.user_id
                  : null
              }
              busy={saving}
              onEdit={canWrite ? () => setEdit(task) : null}
              onToggle={canWrite ? () => change(task) : null}
              onDelete={canDelete ? () => change(task, true) : null}
            />
          ))
        ) : (
          !error && (
            <div className="empty">
              <ListChecks size={40} />
              <h2>No tasks yet</h2>
              <p>
                {canWrite
                  ? 'Create a task to get started.'
                  : 'No tasks to display.'}
              </p>
            </div>
          )
        )}
      </section>
      <footer>
        <label>
          Per page
          <select
            value={size}
            onChange={(e) => {
              setSize(Number(e.target.value));
              setPage(1);
            }}
          >
            {[5, 10, 20, 50, 100].map((n) => (
              <option key={n}>{n}</option>
            ))}
          </select>
        </label>
        <span>
          Page {page} of {pages}
        </span>
        <button
          className="icon"
          aria-label="Previous page"
          disabled={page <= 1 || loading}
          onClick={() => setPage(page - 1)}
        >
          <ChevronLeft />
        </button>
        <button
          className="icon"
          aria-label="Next page"
          disabled={page >= pages || loading}
          onClick={() => setPage(page + 1)}
        >
          <ChevronRight />
        </button>
      </footer>
      {edit && (
        <TaskEditor
          task={edit}
          people={canList ? people : []}
          owner={owner || user.user_id}
          saving={saving}
          onSave={save}
          onClose={() => setEdit(null)}
        />
      )}
    </>
  );
}
