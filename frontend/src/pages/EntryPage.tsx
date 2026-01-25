import { SettingsPopover } from "@/components/SettingsPopover";
import { useEffect, useRef, useState } from "react";

export const EntryPage = () => {
  const inputRef = useRef<HTMLInputElement>(null);
  const [slateName, setSlateName] = useState("");

  useEffect(() => {
    const handleKeyDown = () => inputRef.current?.focus();
    document.addEventListener("keydown", handleKeyDown);
    return () => document.removeEventListener("keydown", handleKeyDown);
  }, []);

  return (
    <main className="min-h-screen flex flex-col">
      <header className="flex flex-row-reverse">
        <SettingsPopover />
      </header>

      <div className="flex-1 flex flex-col items-center justify-center pb-48 space-y-4">
        <h1>Slate</h1>

        <div className="flex mt-24">
          <p>slate.com/</p>
          <span>
            {slateName || "\u00A0"}
          </span>

          <input
            ref={inputRef}
            value={slateName}
            onChange={(e) => setSlateName(e.currentTarget.value)}
            className="absolute opacity-0 pointer-events-none"
            autoComplete="off"
            spellCheck={false}
          />
        </div>

        <p>Type a name and press Enter</p>
      </div>
    </main>
  )
}
