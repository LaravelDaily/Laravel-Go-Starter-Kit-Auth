import '../css/app.css';
import { createInertiaApp } from '@inertiajs/react';

import { TooltipProvider } from '@/components/ui/tooltip';
import AppLayout from '@/layouts/app-layout';
import AuthLayout from '@/layouts/auth-layout';

void createInertiaApp({
    serverHead: true,
    layout: (name) => {
        if (name === 'Welcome' || name === 'Error') {
            return null;
        }

        return name.startsWith('auth/') ? AuthLayout : AppLayout;
    },
    withApp: (app) => <TooltipProvider delayDuration={0}>{app}</TooltipProvider>,
    progress: {
        color: '#F53003',
    },
});
