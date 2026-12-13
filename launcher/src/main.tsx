import { createRoot } from 'react-dom/client';

const root = document.getElementById('root');
if (!root) {
  throw new Error('Launcher document is missing its React root');
}

createRoot(root).render(
  <main>
    <h1>Nexora <span>Client</span></h1>
    <p>Foundation for Minecraft Java 26.1.2 with Fabric</p>
  </main>,
);
