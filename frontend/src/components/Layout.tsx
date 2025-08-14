import React from 'react';
import { Outlet } from 'react-router-dom';
import { Mic, Settings, Home, FileText, Shield, Bot } from 'lucide-react';
import { Link, useLocation } from 'react-router-dom';
import BrandedLogo from './branding/BrandedLogo';
import { useBranding } from '../contexts/BrandingContext';

const Layout: React.FC = () => {
  const location = useLocation();
  const { hasFeature } = useBranding();

  const navigation = [
    { name: 'Dashboard', href: '/dashboard', icon: Home },
    { name: 'Sessions', href: '/dashboard/interviews', icon: Mic },
    { name: 'Reports', href: '/dashboard/reports', icon: FileText },
    { name: 'Bot Configuration', href: '/dashboard/bot-config', icon: Bot },
    { name: 'Settings', href: '/dashboard/settings', icon: Settings },
  ];

  // Add admin link for users with admin access
  if (hasFeature('admin_access')) {
    navigation.push({ name: 'Admin', href: '/dashboard/admin', icon: Shield });
  }

  return (
    <div className="min-h-screen bg-gray-50">
      {/* Sidebar */}
      <div className="fixed inset-y-0 left-0 w-64 bg-white shadow-lg z-30">
        {/* Logo */}
        <div className="flex h-16 items-center justify-center border-b border-gray-200">
          <BrandedLogo size="md" />
        </div>
        
        {/* Navigation */}
        <nav className="mt-8">
          <div className="space-y-1 px-4">
            {navigation.map((item) => {
              const Icon = item.icon;
              const isActive = location.pathname === item.href || 
                             (item.href !== '/dashboard' && location.pathname.startsWith(item.href));
              return (
                <Link
                  key={item.name}
                  to={item.href}
                  className={`
                    group flex items-center rounded-md px-3 py-2 text-sm font-medium transition-colors
                    ${isActive
                      ? 'bg-primary-100 text-primary-900 border-r-2 border-primary-600'
                      : 'text-gray-600 hover:bg-gray-50 hover:text-gray-900'
                    }
                  `}
                >
                  <Icon
                    className={`
                      mr-3 h-5 w-5 transition-colors
                      ${isActive ? 'text-primary-600' : 'text-gray-400 group-hover:text-gray-500'}
                    `}
                  />
                  {item.name}
                </Link>
              );
            })}
          </div>
        </nav>
      </div>

      {/* Main content */}
      <div className="pl-64">
        {/* Top bar */}
        <div className="sticky top-0 z-20 flex h-16 items-center justify-between border-b border-gray-200 bg-white px-6 shadow-sm">
          <div className="flex items-center">
            <h1 className="text-lg font-medium text-gray-900">
              Interview Management Platform
            </h1>
          </div>
          <div className="flex items-center space-x-4">
            <div className="flex items-center space-x-2">
              <div className="h-8 w-8 rounded-full bg-primary-100 flex items-center justify-center">
                <span className="text-sm font-medium text-primary-700">U</span>
              </div>
              <span className="text-sm font-medium text-gray-700">User</span>
            </div>
          </div>
        </div>
        
        {/* Page content */}
        <main className="p-6">
          <Outlet />
        </main>
      </div>
    </div>
  );
};

export default Layout;
