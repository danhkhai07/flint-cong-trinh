import { createContext, useContext } from 'react';

/** What can be started from anywhere, for the site a page is about. */
export interface Anywhere { hazard: (site?: string) => void; broken: () => void }
export const AnywhereContext = createContext<Anywhere>({ hazard: () => undefined, broken: () => undefined });
export const useAnywhere = () => useContext(AnywhereContext);
