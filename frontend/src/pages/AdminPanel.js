import React, { useEffect, useState } from 'react';
import { Trash2 } from 'lucide-react';
import { api } from '../services/api';
import { useUser } from '../context/UserContext';

export default function AdminPanel() {
  const { user } = useUser();
  const [people, setPeople] = useState([]);
  const [error, setError] = useState('');
  useEffect(() => {
    api('/users')
      .then(({ data }) => setPeople(data))
      .catch((e) => setError(e.message));
  }, []);
  async function remove(person) {
    if (
      !window.confirm(
        'Deactivate ' + person.username + ' and revoke their access?',
      )
    )
      return;
    try {
      await api('/users/' + person.id, 'DELETE');
      setPeople((old) => old.filter((p) => p.id !== person.id));
    } catch (e) {
      setError(e.message);
    }
  }
  return (
    <>
      <header>
        <h1>People</h1>
      </header>
      {error && <p role="alert">{error}</p>}
      <section className="panel">
        {people.map((person) => (
          <div className="row" key={person.id}>
            <span className="avatar">{person.username[0].toUpperCase()}</span>
            <div className="grow">
              <strong>{person.username}</strong>
              <p>{person.email}</p>
            </div>
            {person.id === user.user_id ? (
              <span className="pill">You</span>
            ) : (
              <button className="danger" onClick={() => remove(person)}>
                <Trash2 />
                Deactivate
              </button>
            )}
          </div>
        ))}
      </section>
    </>
  );
}
