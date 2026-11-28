import { APP_NAME } from "@ateam/shared";

export default function App() {
  return (
    <div className="flex h-screen items-center justify-center bg-neutral-950 text-neutral-100">
      <div className="text-center">
        <h1 className="text-2xl font-semibold">{APP_NAME}</h1>
        <p className="mt-2 text-sm text-neutral-400">
          Local-first multi-agent collaboration workspace
        </p>
      </div>
    </div>
  );
}
