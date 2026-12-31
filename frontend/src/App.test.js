import { render, screen, fireEvent } from '@testing-library/react';
import App from './App';
import { UserProvider } from './context/UserContext';
import TaskCard from './components/TaskCard';

test('anonymous visitors can reach registration', () => {
  render(
    <UserProvider>
      <App />
    </UserProvider>,
  );
  fireEvent.click(screen.getByRole('link', { name: 'Create account' }));
  expect(screen.getByLabelText('Email')).toBeRequired();
});

test('task actions follow the permissions supplied by the workspace', () => {
  const toggle = jest.fn();
  render(
    <TaskCard
      task={{ title: 'Review', priority: 'High', completed: false }}
      onToggle={toggle}
    />,
  );
  fireEvent.click(screen.getByRole('checkbox'));
  expect(toggle).toHaveBeenCalledTimes(1);
  expect(
    screen.queryByRole('button', { name: /Delete/ }),
  ).not.toBeInTheDocument();
});
