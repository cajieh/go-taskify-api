import React, { useEffect, useState } from 'react';
import { api } from '../services/api';
import { useUser } from '../context/UserContext';

export default function ProfilePage() {
  const { user } = useUser();
  const [person, setPerson] = useState();
  const [error, setError] = useState('');
  useEffect(() => {
    api('/users/profile')
      .then(({ data }) => setPerson(data))
      .catch((e) => setError(e.message));
  }, []);
  return (
    <>
      <header>
        <h1>Profile</h1>
      </header>
      {error ? (
        <p role="alert">{error}</p>
      ) : person ? (
        <section className="profile panel">
          <span className="avatar">{person.username[0].toUpperCase()}</span>
          <h2>{person.username}</h2>
          <p>{person.email}</p>
          <dl>
            <dt>Role</dt>
            <dd>{user.roles.join(', ')}</dd>
            <dt>Member since</dt>
            <dd>{new Date(person.CreatedAt).toLocaleDateString()}</dd>
            <dt>Account ID</dt>
            <dd>{person.id}</dd>
          </dl>
        </section>
      ) : (
        <p>Loading profile…</p>
      )}
    </>
  );
}
