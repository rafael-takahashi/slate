import { SettingsPopover } from "@/components/SettingsPopover";

export const EntryPage = () => {
  return (
    <main className="min-h-screen flex flex-col">
      <header className="flex flex-row-reverse">
        <SettingsPopover />
      </header>

      <div className="flex-1 flex flex-col items-center justify-center pb-48 space-y-4">
        <h1>Slate</h1>

        <div className="flex mt-24">
          <p>slate.com/</p>
          <input />
        </div>

        <p>Type a name and press Enter</p>
      </div>
    </main>
  )
}
