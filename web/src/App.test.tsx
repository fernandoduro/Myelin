import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { App } from './App';

test('hash routes switch between Sessions and Environment', async () => {
  window.location.hash = '';
  render(<App />);
  expect(screen.getByRole('button', { name: 'Sessions' })).toHaveAttribute('aria-current', 'page');
  await userEvent.click(screen.getByRole('button', { name: 'Environment' }));
  expect(window.location.hash).toBe('#/environment');
  expect(screen.getByRole('button', { name: 'Environment' })).toHaveAttribute('aria-current', 'page');
  expect(screen.queryByRole('link', { name: 'Files (legacy)' })).toBeNull();
});

test('the Catalog tab has its own route', async () => {
  window.location.hash = '#/catalog';
  render(<App />);
  expect(screen.getByRole('button', { name: 'Catalog' })).toHaveAttribute('aria-current', 'page');
});

test('a catalog link carries its origin filter', async () => {
  const { originFromHash } = await import('./App');
  expect(originFromHash('#/catalog?origin=12')).toBe(12);
  expect(originFromHash('#/catalog')).toBe(0);
  expect(originFromHash('#/catalog?origin=-1')).toBe(0);
  expect(originFromHash('#/environment?origin=3')).toBe(0);
});
