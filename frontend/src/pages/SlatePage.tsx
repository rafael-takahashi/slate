import { SettingsPopover } from '@/components/SettingsPopover';
import { useParams } from 'react-router-dom';

export const SlatePage = () => {
  const { id: slateId } = useParams();

  return (
    <main>
      <header className="grid grid-cols-3 items-center">
        <div />
        <div className="p-2">
          <h2 className="text-center">{slateId}</h2>
        </div>
        <div className="flex justify-end">
          <SettingsPopover />
        </div>
      </header>
    </main>
  );
};
