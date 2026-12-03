"use client";

import * as React from "react";

import { getLocalStorageValue, setLocalStorageValue } from "@/lib/local-storage.client";

// Send/newline key behavior for the conversation input. This is a client-only
// preference stored in localStorage, not in the database or synced with an
// account, so it must be configured again in another browser. Issue #39 reverted
// the 0.3.2 Enter-to-send change by restoring Ctrl+Enter as an option.
export type ChatSendMode = "enter" | "ctrl-enter";

export const CHAT_SEND_MODE_KEY = "dracos_chat_send_mode";
export const DEFAULT_CHAT_SEND_MODE: ChatSendMode = "enter";

export const CHAT_SEND_MODE_OPTIONS: { value: ChatSendMode; label: string; labelKey: string }[] = [
  { value: "enter", label: "Enter to send, Shift+Enter for a new line", labelKey: "settings.sendKey.enter" },
  { value: "ctrl-enter", label: "Ctrl+Enter to send, Enter for a new line", labelKey: "settings.sendKey.ctrlEnter" },
];

export function getChatSendModeOptions(t?: (key: string) => string): { value: ChatSendMode; label: string }[] {
  return CHAT_SEND_MODE_OPTIONS.map((opt) => {
    let label = opt.label;
    if (t) {
      const translated = t(opt.labelKey);
      if (translated && translated !== opt.labelKey) {
        label = translated;
      }
    }
    return { value: opt.value, label };
  });
}

function parseMode(raw: string | null): ChatSendMode {
  return raw === "ctrl-enter" || raw === "enter" ? raw : DEFAULT_CHAT_SEND_MODE;
}

// Subscribers in the current tab. The localStorage storage event fires only in
// other tabs, so emit changes here to update this tab's input without a refresh.
const listeners = new Set<() => void>();

function subscribe(listener: () => void) {
  listeners.add(listener);
  window.addEventListener("storage", listener);
  return () => {
    listeners.delete(listener);
    window.removeEventListener("storage", listener);
  };
}

// Return a string primitive: Object.is compares by value, preventing
// useSyncExternalStore from entering a loop.
function getSnapshot(): ChatSendMode {
  return parseMode(getLocalStorageValue(CHAT_SEND_MODE_KEY));
}

// The server has no localStorage, so render the default first and correct it
// from getSnapshot after hydration.
function getServerSnapshot(): ChatSendMode {
  return DEFAULT_CHAT_SEND_MODE;
}

export function useChatSendMode(): ChatSendMode {
  return React.useSyncExternalStore(subscribe, getSnapshot, getServerSnapshot);
}

export function setChatSendMode(mode: ChatSendMode) {
  setLocalStorageValue(CHAT_SEND_MODE_KEY, mode);
  for (const listener of listeners) listener();
}

// shouldSubmitOnKey determines whether a key press submits the message.
// isComposing / keyCode 229 indicates active IME composition; allow it so Enter
// can select a candidate instead of accidentally sending.
// Enter mode excludes only Shift to preserve the 0.3.2 behavior for existing users.
// Ctrl+Enter mode also accepts Cmd on macOS.
export function shouldSubmitOnKey(e: React.KeyboardEvent, mode: ChatSendMode): boolean {
  if (e.key !== "Enter") return false;
  if (e.nativeEvent.isComposing || e.nativeEvent.keyCode === 229) return false;
  if (mode === "ctrl-enter") return e.ctrlKey || e.metaKey;
  return !e.shiftKey;
}
