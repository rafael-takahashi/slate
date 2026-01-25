import { Settings } from 'lucide-react';
import { Popover, PopoverContent, PopoverTrigger } from './ui/popover';
import { Switch } from './ui/switch';

export const SettingsPopover = () => {
  return (
    <Popover>
      <PopoverTrigger asChild>
        <button
          className="p-2 hover:bg-accent hover:text-accent-foreground dark:hover:bg-accent/50 rounded-md"
          aria-label="Settings"
        >
          <Settings size={20} />
        </button>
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
  );
};
