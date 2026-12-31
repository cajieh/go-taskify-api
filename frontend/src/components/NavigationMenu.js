import React from 'react';
import { NavLink } from 'react-router-dom';
import {
  Layers,
  ListChecks,
  CircleUserRound,
  Users,
  LogOut,
  BookOpen,
} from 'lucide-react';
import { useUser } from '../context/UserContext';
import { swaggerURL } from '../services/api';

export function Brand() {
  return (
    <div className="brand">
      <span>
        <Layers size={21} />
      </span>{' '}
      Taskify
    </div>
  );
}
export default function NavigationMenu() {
  const { user, logout } = useUser();
  return (
    <aside>
      <Brand />
      <nav aria-label="Workspace">
        <NavLink to="/tasks">
          <ListChecks />
          Tasks
        </NavLink>
        {user.is_admin && (
          <NavLink to="/admin">
            <Users />
            People
          </NavLink>
        )}
        <NavLink to="/profile">
          <CircleUserRound />
          Profile
        </NavLink>
      </nav>
      <div className="bottom">
        <a href={swaggerURL} target="_blank" rel="noreferrer">
          <BookOpen />
          API docs
        </a>
        <button onClick={logout}>
          <LogOut />
          Sign out
        </button>
      </div>
    </aside>
  );
}
