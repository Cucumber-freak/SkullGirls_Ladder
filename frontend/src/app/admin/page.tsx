"use client";

import { useState } from "react";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { api } from "@/lib/api";
import { SKULLGIRLS_CHARACTERS } from "@/lib/characters";

function useFormState() {
  const [message, setMessage] = useState<{ text: string; error: boolean } | null>(null);
  return { message, setMessage };
}

function FormMessage({ message }: { message: { text: string; error: boolean } | null }) {
  if (!message) return null;
  return (
    <p className={`mt-2 text-sm ${message.error ? "text-red-400" : "text-green-400"}`}>
      {message.text}
    </p>
  );
}

const inputClass =
  "w-full px-3 py-2 rounded bg-[#1e1e2a] border border-[#3a3a4a] text-gray-200 focus:border-purple-500 focus:outline-none";
const btnClass =
  "px-4 py-2 rounded bg-purple-700 text-white hover:bg-purple-600 disabled:opacity-50";
const btnDanger =
  "px-4 py-2 rounded bg-red-700 text-white hover:bg-red-600 disabled:opacity-50";

export default function AdminPage() {
  return (
    <div className="max-w-3xl mx-auto px-4 py-8">
      <div className="bg-yellow-900/30 border border-yellow-600/50 rounded px-4 py-3 mb-8">
        <p className="text-yellow-300 font-semibold text-sm">
          Admin Panel &mdash; Development Only
        </p>
      </div>

      <div className="grid gap-8">
        <AddPlayerForm />
        <SubmitMatchForm />
        <ResetPlayerForm />
        <DeletePlayerForm />
      </div>
    </div>
  );
}

function AddPlayerForm() {
  const qc = useQueryClient();
  const { message, setMessage } = useFormState();
  const [steamId, setSteamId] = useState("");
  const [name, setName] = useState("");

  const mutation = useMutation({
    mutationFn: () => api.adminAddPlayer(steamId, name),
    onSuccess: () => {
      setMessage({ text: "Player added", error: false });
      setSteamId("");
      setName("");
      qc.invalidateQueries({ queryKey: ["leaderboard"] });
    },
    onError: (e: Error) => setMessage({ text: e.message, error: true }),
  });

  return (
    <section className="bg-[#16161e] border border-[#2a2a3a] rounded p-6">
      <h2 className="text-lg font-semibold text-purple-300 mb-4">Add Player</h2>
      <form
        onSubmit={(e) => {
          e.preventDefault();
          mutation.mutate();
        }}
        className="flex flex-col gap-3"
      >
        <input className={inputClass} placeholder="Steam ID" value={steamId} onChange={(e) => setSteamId(e.target.value)} required />
        <input className={inputClass} placeholder="Display Name" value={name} onChange={(e) => setName(e.target.value)} required />
        <button type="submit" className={btnClass} disabled={mutation.isPending}>
          {mutation.isPending ? "Adding..." : "Add Player"}
        </button>
        <FormMessage message={message} />
      </form>
    </section>
  );
}

function SubmitMatchForm() {
  const qc = useQueryClient();
  const { message, setMessage } = useFormState();
  const [p1, setP1] = useState("");
  const [p2, setP2] = useState("");
  const [p1Char, setP1Char] = useState<string>(SKULLGIRLS_CHARACTERS[0].id);
  const [p2Char, setP2Char] = useState<string>(SKULLGIRLS_CHARACTERS[0].id);
  const [winner, setWinner] = useState("p1");

  const mutation = useMutation({
    mutationFn: () => api.adminSubmitMatch(p1, p2, winner === "p1" ? p1 : p2, p1Char, p2Char),
    onSuccess: () => {
      setMessage({ text: "Match submitted", error: false });
      qc.invalidateQueries({ queryKey: ["leaderboard"] });
      qc.invalidateQueries({ queryKey: ["recentMatches"] });
    },
    onError: (e: Error) => setMessage({ text: e.message, error: true }),
  });

  return (
    <section className="bg-[#16161e] border border-[#2a2a3a] rounded p-6">
      <h2 className="text-lg font-semibold text-purple-300 mb-4">Submit Match</h2>
      <form
        onSubmit={(e) => {
          e.preventDefault();
          mutation.mutate();
        }}
        className="flex flex-col gap-3"
      >
        <div className="grid grid-cols-2 gap-3">
          <input className={inputClass} placeholder="Player 1 Steam ID" value={p1} onChange={(e) => setP1(e.target.value)} required />
          <select className={inputClass} value={p1Char} onChange={(e) => setP1Char(e.target.value)}>
            {SKULLGIRLS_CHARACTERS.map(c => <option key={c.id} value={c.id}>{c.name}</option>)}
          </select>
        </div>
        <div className="grid grid-cols-2 gap-3">
          <input className={inputClass} placeholder="Player 2 Steam ID" value={p2} onChange={(e) => setP2(e.target.value)} required />
          <select className={inputClass} value={p2Char} onChange={(e) => setP2Char(e.target.value)}>
            {SKULLGIRLS_CHARACTERS.map(c => <option key={c.id} value={c.id}>{c.name}</option>)}
          </select>
        </div>
        <select
          className={inputClass}
          value={winner}
          onChange={(e) => setWinner(e.target.value)}
        >
          <option value="p1">Player 1 wins</option>
          <option value="p2">Player 2 wins</option>
        </select>
        <button type="submit" className={btnClass} disabled={mutation.isPending}>
          {mutation.isPending ? "Submitting..." : "Submit Match"}
        </button>
        <FormMessage message={message} />
      </form>
    </section>
  );
}

function ResetPlayerForm() {
  const { message, setMessage } = useFormState();
  const [steamId, setSteamId] = useState("");
  const qc = useQueryClient();

  const mutation = useMutation({
    mutationFn: () => api.adminResetPlayer(steamId),
    onSuccess: () => {
      setMessage({ text: "Player rating reset", error: false });
      setSteamId("");
      qc.invalidateQueries({ queryKey: ["leaderboard"] });
    },
    onError: (e: Error) => setMessage({ text: e.message, error: true }),
  });

  return (
    <section className="bg-[#16161e] border border-[#2a2a3a] rounded p-6">
      <h2 className="text-lg font-semibold text-purple-300 mb-4">Reset Player Rating</h2>
      <form
        onSubmit={(e) => {
          e.preventDefault();
          mutation.mutate();
        }}
        className="flex flex-col gap-3"
      >
        <input className={inputClass} placeholder="Steam ID" value={steamId} onChange={(e) => setSteamId(e.target.value)} required />
        <button type="submit" className={btnClass} disabled={mutation.isPending}>
          {mutation.isPending ? "Resetting..." : "Reset Rating"}
        </button>
        <FormMessage message={message} />
      </form>
    </section>
  );
}

function DeletePlayerForm() {
  const { message, setMessage } = useFormState();
  const [steamId, setSteamId] = useState("");
  const qc = useQueryClient();

  const mutation = useMutation({
    mutationFn: () => api.adminDeletePlayer(steamId),
    onSuccess: () => {
      setMessage({ text: "Player deleted", error: false });
      setSteamId("");
      qc.invalidateQueries({ queryKey: ["leaderboard"] });
    },
    onError: (e: Error) => setMessage({ text: e.message, error: true }),
  });

  return (
    <section className="bg-[#16161e] border border-[#2a2a3a] rounded p-6">
      <h2 className="text-lg font-semibold text-purple-300 mb-4">Delete Player</h2>
      <form
        onSubmit={(e) => {
          e.preventDefault();
          mutation.mutate();
        }}
        className="flex flex-col gap-3"
      >
        <input className={inputClass} placeholder="Steam ID" value={steamId} onChange={(e) => setSteamId(e.target.value)} required />
        <button type="submit" className={btnDanger} disabled={mutation.isPending}>
          {mutation.isPending ? "Deleting..." : "Delete Player"}
        </button>
        <FormMessage message={message} />
      </form>
    </section>
  );
}
