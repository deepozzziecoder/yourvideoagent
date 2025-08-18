import React from 'react';
import { SharedLayout } from '../components/SharedLayout';

const PrivacyPolicyPage: React.FC = () => {
  return (
    <SharedLayout>
      <div className="bg-gray-50">
        <div className="max-w-4xl mx-auto py-12 px-4 sm:px-6 lg:px-8">
          <div className="bg-white shadow-sm rounded-lg overflow-hidden">
            <div className="px-6 py-8">
            <h1 className="text-3xl font-bold text-gray-900 mb-8">Privacy Policy</h1>
            
            <div className="prose prose-lg max-w-none">
              <p className="text-gray-600 mb-6">
                <strong>Effective Date:</strong> {new Date().toLocaleDateString()}
              </p>
              
              <p className="text-gray-700 mb-6">
                YourVideoAgent ("we," "our," or "us") is committed to protecting your privacy. 
                This Privacy Policy explains how we collect, use, disclose, and safeguard your 
                information when you use our AI-powered interview platform.
              </p>

              <h2 className="text-2xl font-semibold text-gray-900 mt-8 mb-4">Information We Collect</h2>
              
              <h3 className="text-xl font-medium text-gray-900 mt-6 mb-3">Personal Information</h3>
              <ul className="list-disc pl-6 mb-4 text-gray-700">
                <li>Account information (name, email address, organization details)</li>
                <li>Interview data (audio/video recordings, transcripts, responses)</li>
                <li>Usage data (session logs, feature interactions, performance metrics)</li>
                <li>Payment information (processed securely through Stripe)</li>
              </ul>

              <h3 className="text-xl font-medium text-gray-900 mt-6 mb-3">Automatically Collected Information</h3>
              <ul className="list-disc pl-6 mb-4 text-gray-700">
                <li>Device information and browser type</li>
                <li>IP address and location data</li>
                <li>Cookies and similar tracking technologies</li>
                <li>Platform usage analytics</li>
              </ul>

              <h2 className="text-2xl font-semibold text-gray-900 mt-8 mb-4">How We Use Your Information</h2>
              <ul className="list-disc pl-6 mb-6 text-gray-700">
                <li>Provide and maintain our interview platform services</li>
                <li>Process payments and manage subscriptions</li>
                <li>Generate AI-powered interview insights and analytics</li>
                <li>Improve our services and develop new features</li>
                <li>Send service-related communications and updates</li>
                <li>Ensure platform security and prevent fraud</li>
                <li>Comply with legal obligations</li>
              </ul>

              <h2 className="text-2xl font-semibold text-gray-900 mt-8 mb-4">Third-Party Services</h2>
              <p className="text-gray-700 mb-4">
                We integrate with trusted third-party services to provide our platform functionality:
              </p>

              <h3 className="text-xl font-medium text-gray-900 mt-6 mb-3">Amazon Web Services (AWS)</h3>
              <ul className="list-disc pl-6 mb-4 text-gray-700">
                <li><strong>Purpose:</strong> Cloud hosting, data storage, and email services</li>
                <li><strong>Data Shared:</strong> Account information, interview recordings, transcripts, system logs</li>
                <li><strong>Security:</strong> AWS provides enterprise-grade security with encryption at rest and in transit</li>
                <li><strong>Privacy Policy:</strong> <a href="https://aws.amazon.com/privacy/" className="text-blue-600 hover:underline" target="_blank" rel="noopener noreferrer">AWS Privacy Notice</a></li>
              </ul>

              <h3 className="text-xl font-medium text-gray-900 mt-6 mb-3">Stripe</h3>
              <ul className="list-disc pl-6 mb-4 text-gray-700">
                <li><strong>Purpose:</strong> Payment processing and subscription management</li>
                <li><strong>Data Shared:</strong> Payment information, billing details, transaction history</li>
                <li><strong>Security:</strong> PCI DSS compliant payment processing with tokenization</li>
                <li><strong>Privacy Policy:</strong> <a href="https://stripe.com/privacy" className="text-blue-600 hover:underline" target="_blank" rel="noopener noreferrer">Stripe Privacy Policy</a></li>
              </ul>

              <h3 className="text-xl font-medium text-gray-900 mt-6 mb-3">Recall.ai</h3>
              <ul className="list-disc pl-6 mb-4 text-gray-700">
                <li><strong>Purpose:</strong> Meeting recording and transcription services</li>
                <li><strong>Data Shared:</strong> Interview recordings, participant information, meeting metadata</li>
                <li><strong>Security:</strong> SOC 2 Type II compliant with end-to-end encryption</li>
                <li><strong>Privacy Policy:</strong> <a href="https://www.recall.ai/privacy-policy" className="text-blue-600 hover:underline" target="_blank" rel="noopener noreferrer">Recall.ai Privacy Policy</a></li>
              </ul>

              <h3 className="text-xl font-medium text-gray-900 mt-6 mb-3">Google Gemini AI</h3>
              <ul className="list-disc pl-6 mb-4 text-gray-700">
                <li><strong>Purpose:</strong> AI-powered interview analysis and insights generation</li>
                <li><strong>Data Shared:</strong> Interview transcripts, conversation context (anonymized when possible)</li>
                <li><strong>Security:</strong> Enterprise-grade AI services with data processing agreements</li>
                <li><strong>Privacy Policy:</strong> <a href="https://policies.google.com/privacy" className="text-blue-600 hover:underline" target="_blank" rel="noopener noreferrer">Google Privacy Policy</a></li>
              </ul>

              <h2 className="text-2xl font-semibold text-gray-900 mt-8 mb-4">Data Security</h2>
              <p className="text-gray-700 mb-4">
                We implement industry-standard security measures to protect your information:
              </p>
              <ul className="list-disc pl-6 mb-6 text-gray-700">
                <li>Encryption of data in transit and at rest</li>
                <li>Secure authentication and access controls</li>
                <li>Regular security audits and monitoring</li>
                <li>Employee training on data protection</li>
                <li>Compliance with SOC 2 and other security frameworks</li>
              </ul>

              <h2 className="text-2xl font-semibold text-gray-900 mt-8 mb-4">Data Retention</h2>
              <p className="text-gray-700 mb-6">
                We retain your information for as long as necessary to provide our services and comply 
                with legal obligations. Interview data may be retained for analysis purposes unless you 
                request deletion. You can request data deletion at any time through your account settings 
                or by contacting us.
              </p>

              <h2 className="text-2xl font-semibold text-gray-900 mt-8 mb-4">Your Rights</h2>
              <p className="text-gray-700 mb-4">
                Depending on your location, you may have the following rights:
              </p>
              <ul className="list-disc pl-6 mb-6 text-gray-700">
                <li>Access to your personal information</li>
                <li>Correction of inaccurate data</li>
                <li>Deletion of your data</li>
                <li>Data portability</li>
                <li>Restriction of processing</li>
                <li>Objection to processing</li>
              </ul>

              <h2 className="text-2xl font-semibold text-gray-900 mt-8 mb-4">Cookies and Tracking</h2>
              <p className="text-gray-700 mb-6">
                We use cookies and similar technologies to enhance your experience, analyze usage, 
                and provide personalized content. You can manage cookie preferences through your 
                browser settings, though this may affect platform functionality.
              </p>

              <h2 className="text-2xl font-semibold text-gray-900 mt-8 mb-4">International Data Transfers</h2>
              <p className="text-gray-700 mb-6">
                Your information may be transferred to and processed in countries other than your own. 
                We ensure appropriate safeguards are in place, including data processing agreements 
                and adherence to international data protection frameworks.
              </p>

              <h2 className="text-2xl font-semibold text-gray-900 mt-8 mb-4">Children's Privacy</h2>
              <p className="text-gray-700 mb-6">
                Our services are not intended for individuals under 18 years of age. We do not 
                knowingly collect personal information from children under 18.
              </p>

              <h2 className="text-2xl font-semibold text-gray-900 mt-8 mb-4">Changes to This Policy</h2>
              <p className="text-gray-700 mb-6">
                We may update this Privacy Policy periodically. We will notify you of material 
                changes via email or through our platform. Your continued use constitutes acceptance 
                of the updated policy.
              </p>

              <h2 className="text-2xl font-semibold text-gray-900 mt-8 mb-4">Contact Us</h2>
              <p className="text-gray-700 mb-4">
                If you have questions about this Privacy Policy or our data practices, please contact us:
              </p>
              <div className="bg-gray-50 p-4 rounded-lg">
                <p className="text-gray-700">
                  <strong>Email:</strong> privacy@yourvideoagent.com<br />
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

export default PrivacyPolicyPage;
