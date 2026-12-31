import React, { useEffect, useRef, useState } from 'react';
import { Pencil, Trash2, CalendarDays, X } from 'lucide-react';

export default function TaskCard({
  task,
  owner,
  busy,
  onToggle,
  onEdit,
  onDelete,
}) {
  const due = task.due_date && new Date(task.due_date);
  return (
    <article className="row">
      <input
        type="checkbox"
        aria-label={'Complete ' + task.title}
        checked={task.completed}
        onChange={onToggle || undefined}
        disabled={busy || !onToggle}
      />
      <div className="grow">
        <strong className={task.completed ? 'done' : ''}>{task.title}</strong>
        {task.description && <p>{task.description}</p>}
        {owner && <small>{owner}</small>}
      </div>
      <div className="metadata">
        {due && (
          <span className="date">
            <CalendarDays />
            {due.toLocaleDateString(undefined, {
              month: 'short',
              day: 'numeric',
              year: 'numeric',
              timeZone: 'UTC',
            })}
          </span>
        )}
        <span className={'pill ' + task.priority}>{task.priority}</span>
      </div>
      <div className="actions">
        {onEdit && (
          <button
            className="icon"
            disabled={busy}
            aria-label={'Edit ' + task.title}
            onClick={onEdit}
          >
            <Pencil />
          </button>
        )}
        {onDelete && (
          <button
            className="icon danger"
            disabled={busy}
            aria-label={'Delete ' + task.title}
            onClick={onDelete}
          >
            <Trash2 />
          </button>
        )}
      </div>
    </article>
  );
}

export function TaskEditor({ task, people, owner, saving, onSave, onClose }) {
  const ref = useRef(null);
  const [error, setError] = useState('');
  useEffect(() => {
    ref.current.showModal();
  }, []);
  async function submit(e) {
    e.preventDefault();
    const body = Object.fromEntries(new FormData(e.currentTarget));
    body.title = body.title.trim();
    if (!body.title) {
      setError('Enter a title.');
      return;
    }
    const previous = task.due_date?.slice(0, 10) || '';
    if (body.due_date === previous) delete body.due_date;
    else body.due_date = body.due_date ? body.due_date + 'T00:00:00Z' : null;
    try {
      await onSave(body);
    } catch (err) {
      setError(err.message);
    }
  }
  return (
    <dialog
      ref={ref}
      aria-labelledby="editor-title"
      onCancel={(e) => {
        e.preventDefault();
        if (!saving) onClose();
      }}
    >
      <form onSubmit={submit}>
        <div className="heading">
          <h2 id="editor-title">{task.id ? 'Edit task' : 'New task'}</h2>
          <button
            type="button"
            aria-label="Close"
            className="icon"
            disabled={saving}
            onClick={onClose}
          >
            <X />
          </button>
        </div>
        <label>
          Title
          <input
            name="title"
            required
            maxLength={255}
            defaultValue={task.title}
          />
        </label>
        <label>
          Description
          <textarea
            name="description"
            rows={3}
            defaultValue={task.description}
          />
        </label>
        <div className="fields">
          <label>
            Due date
            <input
              type="date"
              name="due_date"
              defaultValue={task.due_date?.slice(0, 10)}
            />
          </label>
          <label>
            Priority
            <select name="priority" defaultValue={task.priority || 'Low'}>
              <option>Low</option>
              <option>Medium</option>
              <option>High</option>
            </select>
          </label>
        </div>
        {!task.id && people.length > 0 && (
          <label>
            Owner
            <select name="user_id" defaultValue={owner}>
              {people.map((p) => (
                <option key={p.id} value={p.id}>
                  {p.username}
                </option>
              ))}
            </select>
          </label>
        )}
        {error && <p role="alert">{error}</p>}
        <div className="buttons">
          <button type="button" disabled={saving} onClick={onClose}>
            Cancel
          </button>
          <button className="primary" disabled={saving}>
            {task.id ? 'Save changes' : 'Create task'}
          </button>
        </div>
      </form>
    </dialog>
  );
}
