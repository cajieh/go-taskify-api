import React, {
  createContext,
  useContext,
  useEffect,
  useSyncExternalStore,
} from 'react';
import { jwtDecode } from 'jwt-decode';
import { logout, renew, snapshot, subscribe } from '../services/api';

const UserContext = createContext(null);
export const useUser = () => useContext(UserContext);
export function UserProvider({ children }) {
  const session = useSyncExternalStore(subscribe, snapshot);
  useEffect(() => {
    if (!session) return;
    const check = () => {
      if (!document.hidden) renew().catch(() => {});
    };
    check();
    const timer = setInterval(check, 20000);
    document.addEventListener('visibilitychange', check);
    return () => {
      clearInterval(timer);
      document.removeEventListener('visibilitychange', check);
    };
  }, [session]);
  const user = session ? jwtDecode(session.access_token) : null;
  return (
    <UserContext.Provider value={{ user, logout }}>
      {children}
    </UserContext.Provider>
  );
}
