import React from 'react';
import { useAuth } from '../hooks';
import { Card, CardContent, CardHeader } from '../components/ui';

export const Dashboard: React.FC = () => {
  const { user, logout } = useAuth();

  return (
    <div className="min-h-screen bg-gray-50">
      <nav className="bg-white shadow">
        <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
          <div className="flex justify-between h-16">
            <div className="flex items-center">
              <h1 className="text-xl font-semibold">E-Commerce Dashboard</h1>
            </div>
            <div className="flex items-center space-x-4">
              <span className="text-gray-700">Welcome, {user?.first_name}</span>
              <button
                onClick={logout}
                className="text-red-600 hover:text-red-800"
              >
                Logout
              </button>
            </div>
          </div>
        </div>
      </nav>

      <main className="max-w-7xl mx-auto py-6 sm:px-6 lg:px-8">
        <div className="px-4 py-6 sm:px-0">
          <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
            <Card>
              <CardHeader>
                <h3 className="text-lg font-medium">Profile</h3>
              </CardHeader>
              <CardContent>
                <p className="text-gray-600">Manage your account settings</p>
                <a href="/profile" className="text-blue-600 hover:text-blue-800 mt-2 inline-block">
                  View Profile →
                </a>
              </CardContent>
            </Card>

            <Card>
              <CardHeader>
                <h3 className="text-lg font-medium">Products</h3>
              </CardHeader>
              <CardContent>
                <p className="text-gray-600">Browse our product catalog</p>
                <a href="/products" className="text-blue-600 hover:text-blue-800 mt-2 inline-block">
                  View Products →
                </a>
              </CardContent>
            </Card>

            <Card>
              <CardHeader>
                <h3 className="text-lg font-medium">Account Status</h3>
              </CardHeader>
              <CardContent>
                <div className="space-y-2">
                  <p className="text-sm">
                    <span className="font-medium">Email:</span> {user?.email}
                  </p>
                  <p className="text-sm">
                    <span className="font-medium">Status:</span>{' '}
                    <span className={user?.is_active ? 'text-green-600' : 'text-red-600'}>
                      {user?.is_active ? 'Active' : 'Inactive'}
                    </span>
                  </p>
                  <p className="text-sm">
                    <span className="font-medium">Email Verified:</span>{' '}
                    <span className={user?.email_verified ? 'text-green-600' : 'text-red-600'}>
                      {user?.email_verified ? 'Yes' : 'No'}
                    </span>
                  </p>
                  <p className="text-sm">
                    <span className="font-medium">MFA:</span>{' '}
                    <span className={user?.mfa_enabled ? 'text-green-600' : 'text-gray-600'}>
                      {user?.mfa_enabled ? 'Enabled' : 'Disabled'}
                    </span>
                  </p>
                </div>
              </CardContent>
            </Card>
          </div>
        </div>
      </main>
    </div>
  );
};