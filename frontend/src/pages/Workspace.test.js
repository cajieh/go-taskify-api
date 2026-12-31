import { render, screen, fireEvent, waitFor } from '@testing-library/react';
import { MemoryRouter } from 'react-router-dom';
import TasksPage from './TasksPage';
import ProfilePage from './ProfilePage';
import LoginPage from './LoginPage';
import AdminPanel from './AdminPanel';
import { api, signIn } from '../services/api';
import { useUser } from '../context/UserContext';

jest.mock('../services/api', () => ({ api: jest.fn(), signIn: jest.fn() }));
jest.mock('../context/UserContext', () => ({ useUser: jest.fn() }));
const member = {
  id: '1',
  username: 'Sam',
  email: 'sam@example.org',
  CreatedAt: '2030-03-11T00:00:00Z',
};
const me = {
  user_id: '1',
  roles: ['user'],
  permissions: [{ resource: 'task', actions: ['read', 'write'] }],
};

beforeEach(() => {
  useUser.mockReturnValue({ user: me });
});
afterEach(() => {
  jest.restoreAllMocks();
});

test('login displays an authentication error without disclosing the username', async () => {
  signIn.mockRejectedValueOnce({ status: 401 });
  render(
    <MemoryRouter>
      <LoginPage />
    </MemoryRouter>,
  );
  fireEvent.change(screen.getByLabelText('Username'), {
    target: { value: 'Sam' },
  });
  fireEvent.change(screen.getByLabelText('Password'), {
    target: { value: 'secret' },
  });
  fireEvent.click(screen.getByRole('button', { name: 'Sign in' }));
  expect(await screen.findByRole('alert')).toHaveTextContent(
    'Check your username',
  );
});
test('profile renders current account and role', async () => {
  api.mockResolvedValueOnce({ data: member });
  render(<ProfilePage />);
  expect(await screen.findByText(member.email)).toBeVisible();
  expect(screen.getByText('user')).toBeVisible();
});
test('only another account can be deactivated and cancellation preserves it', async () => {
  const confirm = jest
    .spyOn(window, 'confirm')
    .mockReturnValueOnce(false)
    .mockReturnValueOnce(true);
  api
    .mockResolvedValueOnce({ data: [member, { id: '2', username: 'Jo' }] })
    .mockResolvedValueOnce({});
  render(<AdminPanel />);
  const remove = await screen.findByRole('button', { name: 'Deactivate' });
  fireEvent.click(remove);
  expect(confirm).toHaveBeenCalled();
  expect(api).toHaveBeenCalledTimes(1);
  fireEvent.click(remove);
  await waitFor(() => expect(screen.queryByText('Jo')).not.toBeInTheDocument());
  expect(api).toHaveBeenLastCalledWith('/users/2', 'DELETE');
});

test('workspace uses server pagination and submits trimmed task titles', async () => {
  HTMLDialogElement.prototype.showModal = function () {
    this.setAttribute('open', '');
  };
  api.mockResolvedValue({
    data: [{ title: 'Initial', id: 'abc', priority: 'Low', completed: false }],
    total: 11,
  });
  render(<TasksPage />);
  expect(await screen.findByText('Page 1 of 2')).toBeVisible();
  fireEvent.click(screen.getByRole('button', { name: 'Next page' }));
  await waitFor(() => expect(api.mock.calls[1][0]).toContain('page=2'));
  fireEvent.click(screen.getByRole('button', { name: 'New task' }));
  fireEvent.change(screen.getByLabelText('Title'), {
    target: { value: '  Another  ' },
  });
  fireEvent.click(screen.getByRole('button', { name: 'Create task' }));
  await waitFor(() =>
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument(),
  );
  expect(api).toHaveBeenCalledWith('/tasks', 'POST', {
    title: 'Another',
    description: '',
    priority: 'Low',
  });
  expect(await screen.findByText('Page 1 of 2')).toBeVisible();
  delete HTMLDialogElement.prototype.showModal;
});
