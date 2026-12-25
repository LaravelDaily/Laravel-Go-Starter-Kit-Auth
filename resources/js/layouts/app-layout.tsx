import type { ReactNode } from 'react';

import { AppSidebar } from '@/components/app-sidebar';
import { SidebarInset, SidebarProvider, SidebarTrigger } from '@/components/ui/sidebar';

export default function AppLayout({ children }: { children: ReactNode }) {
    return (
        <SidebarProvider>
            <AppSidebar />
            <SidebarInset className="min-w-0 overflow-x-clip">
                <header className="flex h-16 shrink-0 items-center border-b border-sidebar-border/50 px-6 md:px-4">
                    <SidebarTrigger className="-ml-1" />
                </header>
                {children}
            </SidebarInset>
        </SidebarProvider>
    );
}
