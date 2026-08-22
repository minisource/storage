import { redirect } from 'next/navigation';

/**
 * Root page — immediately redirects to /files.
 * All authenticated traffic lands on the file explorer.
 */
export default function HomePage() {
  redirect('/files');
}
