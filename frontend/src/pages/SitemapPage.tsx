import React from 'react';
import { Link } from 'react-router-dom';
import { SharedLayout } from '../components/SharedLayout';

const SitemapPage: React.FC = () => {
  return (
    <SharedLayout>
      <div className="bg-gray-50">
        <div className="max-w-4xl mx-auto py-12 px-4 sm:px-6 lg:px-8">
          <div className="bg-white shadow-sm rounded-lg overflow-hidden">
            <div className="px-6 py-8">
              <div className="flex items-center mb-8">
                <img src="/favi.jpeg" alt="YourVideoAgent Logo" className="w-8 h-8 mr-3 rounded" />
                <h1 className="text-3xl font-bold text-gray-900">YourVideoAgent Sitemap</h1>
              </div>
              
              <p className="text-gray-700 mb-8">
                Welcome to YourVideoAgent's sitemap. Here you can find all the main pages and sections of our AI-powered meeting intelligence platform.
              </p>
              
              <div className="grid md:grid-cols-2 gap-8">
                <div>
                  <h2 className="text-2xl font-semibold text-gray-900 mb-4 flex items-center">
                    🏠 Main Pages
                  </h2>
                  <ul className="space-y-3">
                    <li className="bg-gray-50 p-3 rounded-lg">
                      <Link to="/" className="text-blue-600 hover:underline font-medium">Homepage</Link>
                      <div className="text-gray-600 text-sm mt-1">Main landing page with platform overview and key features</div>
                    </li>
                    <li className="bg-gray-50 p-3 rounded-lg">
                      <Link to="/landing" className="text-blue-600 hover:underline font-medium">Full Landing Page</Link>
                      <div className="text-gray-600 text-sm mt-1">Comprehensive product information and feature showcase</div>
                    </li>
                    <li className="bg-gray-50 p-3 rounded-lg">
                      <Link to="/pricing" className="text-blue-600 hover:underline font-medium">Pricing</Link>
                      <div className="text-gray-600 text-sm mt-1">Subscription plans and pricing information</div>
                    </li>
                  </ul>
                </div>
                
                <div>
                  <h2 className="text-2xl font-semibold text-gray-900 mb-4 flex items-center">
                    🔐 Authentication
                  </h2>
                  <ul className="space-y-3">
                    <li className="bg-gray-50 p-3 rounded-lg">
                      <Link to="/login" className="text-blue-600 hover:underline font-medium">Sign In</Link>
                      <div className="text-gray-600 text-sm mt-1">Login to your YourVideoAgent account</div>
                    </li>
                    <li className="bg-gray-50 p-3 rounded-lg">
                      <Link to="/signup" className="text-blue-600 hover:underline font-medium">Sign Up</Link>
                      <div className="text-gray-600 text-sm mt-1">Create a new account and start your journey</div>
                    </li>
                    <li className="bg-gray-50 p-3 rounded-lg">
                      <Link to="/forgot-password" className="text-blue-600 hover:underline font-medium">Forgot Password</Link>
                      <div className="text-gray-600 text-sm mt-1">Reset your password if you've forgotten it</div>
                    </li>
                  </ul>
                </div>
                
                <div>
                  <h2 className="text-2xl font-semibold text-gray-900 mb-4 flex items-center">
                    📋 Legal & Support
                  </h2>
                  <ul className="space-y-3">
                    <li className="bg-gray-50 p-3 rounded-lg">
                      <Link to="/privacy" className="text-blue-600 hover:underline font-medium">Privacy Policy</Link>
                      <div className="text-gray-600 text-sm mt-1">How we collect, use, and protect your data</div>
                    </li>
                    <li className="bg-gray-50 p-3 rounded-lg">
                      <Link to="/terms" className="text-blue-600 hover:underline font-medium">Terms of Service</Link>
                      <div className="text-gray-600 text-sm mt-1">Terms and conditions for using our platform</div>
                    </li>
                  </ul>
                </div>
                
                <div>
                  <h2 className="text-2xl font-semibold text-gray-900 mb-4 flex items-center">
                    📚 Documentation & Technical
                  </h2>
                  <ul className="space-y-3">
                    <li className="bg-gray-50 p-3 rounded-lg">
                      <a href="/docs/api-reference.html" target="_blank" rel="noopener noreferrer" className="text-blue-600 hover:underline font-medium">
                        API Documentation
                      </a>
                      <div className="text-gray-600 text-sm mt-1">Complete API reference for developers</div>
                    </li>
                    <li className="bg-gray-50 p-3 rounded-lg">
                      <a href="/sitemap.xml" className="text-blue-600 hover:underline font-medium">XML Sitemap</a>
                      <div className="text-gray-600 text-sm mt-1">Machine-readable sitemap for search engines</div>
                    </li>
                    <li className="bg-gray-50 p-3 rounded-lg">
                      <a href="/robots.txt" className="text-blue-600 hover:underline font-medium">Robots.txt</a>
                      <div className="text-gray-600 text-sm mt-1">Instructions for search engine crawlers</div>
                    </li>
                  </ul>
                </div>
              </div>
              
              <div className="mt-12 pt-8 border-t border-gray-200">
                <div className="bg-blue-50 p-6 rounded-lg">
                  <h3 className="text-lg font-semibold text-gray-900 mb-2">About YourVideoAgent</h3>
                  <p className="text-gray-700 mb-2">
                    We provide AI-powered real-time meeting intelligence that transforms your video meetings 
                    with live insights, specialized interview bots, and intelligent transcription.
                  </p>
                  <p className="text-gray-600 text-sm">
                    Last updated: August 18, 2025
                  </p>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>
    </SharedLayout>
  );
};

export default SitemapPage;
