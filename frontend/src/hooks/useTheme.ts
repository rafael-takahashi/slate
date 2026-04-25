import { useEffect } from 'react'
import { useLocalStorage } from './useLocalStorage'

export function useTheme(): [boolean, (v: boolean) => void] {
  const [dark, setDark] = useLocalStorage<boolean>('slate.darkMode', false)
  useEffect(() => {
    document.documentElement.dataset.theme = dark ? 'dark' : 'light'
  }, [dark])
  return [dark, setDark]
}
