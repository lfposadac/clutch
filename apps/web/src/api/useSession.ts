import { useSyncExternalStore } from 'react'
import { hasSession, onSessionChange } from './session'

export const useSignedIn = () => useSyncExternalStore(onSessionChange, hasSession)
