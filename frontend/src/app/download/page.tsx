export default function DownloadPage() {
  return (
    <main className="flex min-h-[calc(100vh-4rem)] flex-col items-center justify-center px-4 text-center">
      <svg
        xmlns="http://www.w3.org/2000/svg"
        viewBox="0 0 24 24"
        fill="none"
        stroke="currentColor"
        strokeWidth={1.5}
        strokeLinecap="round"
        strokeLinejoin="round"
        className="mb-6 h-16 w-16 text-purple-400"
      >
        <path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4" />
        <polyline points="7 10 12 15 17 10" />
        <line x1="12" y1="15" x2="12" y2="3" />
      </svg>

      <h1 className="mb-4 text-4xl font-bold text-white">Download</h1>

      <p className="mb-6 animate-pulse text-2xl font-semibold text-purple-400">
        Coming Soon
      </p>

      <p className="max-w-md text-neutral-400">
        The Skullgirls ranked match client is currently in development. It will
        automatically detect match results and submit them to the ladder.
      </p>
    </main>
  );
}
