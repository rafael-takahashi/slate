import { Settings } from 'lucide-react'
import { Popover, PopoverContent, PopoverTrigger } from "./ui/popover"
import { Button } from "./ui/button"
import { Switch } from './ui/switch'

export const SettingsPopover = () => {
  return (
    <Popover>
      <PopoverTrigger asChild>
        <Button variant="ghost" size="icon" aria-label="Settings">
          <Settings size={48} />
        </Button>
      </PopoverTrigger>
      <PopoverContent>
        <div className="space-y-3">
          <div className="flex items-center justify-between">
            <span className="text-sm">Dark Mode</span>
            <Switch id="dark-mode" />
          </div>

          <div className="flex items-center justify-between">
            <span className="text-sm">Source View</span>
            <Switch id="source-view" />
          </div>
        </div>
      </PopoverContent>
    </Popover>
  )
}
