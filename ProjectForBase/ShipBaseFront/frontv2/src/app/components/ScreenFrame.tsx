import type { ReactNode } from 'react';

export function ScreenFrame({ children }: { children: ReactNode }) {
  return (
    <main className="figmaScreen">
      <img className="bg" src="/9da6100bec56274648cdc30cf7c6bd511dae721e.png" alt="" />
      <div className="darkVeil" />
      {children}
    </main>
  );
}
