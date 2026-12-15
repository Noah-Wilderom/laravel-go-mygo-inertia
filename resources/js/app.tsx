import '../css/app.css';
import { createInertiaApp } from '@inertiajs/react';
import Welcome from './pages/Welcome';

void createInertiaApp({
    resolve(name) {
        if (name === 'Welcome') return Welcome;
        throw new Error(`Unknown Inertia page: ${name}`);
    },
    progress: { color: '#ef4136' },
});
