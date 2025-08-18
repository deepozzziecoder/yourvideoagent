import React from 'react';
import { SharedLayout } from '../components/SharedLayout';

const TermsOfServicePage: React.FC = () => {
  return (
    <SharedLayout>
      <div className="bg-gray-50">
        <div className="max-w-4xl mx-auto py-12 px-4 sm:px-6 lg:px-8">
          <div className="bg-white shadow-sm rounded-lg overflow-hidden">
            <div className="px-6 py-8">
            <h1 className="text-3xl font-bold text-gray-900 mb-8">Terms of Service</h1>
            
            <div className="prose prose-lg max-w-none">
              <p className="text-gray-600 mb-6">
                <strong>Effective Date:</strong> {new Date().toLocaleDateString()}
              </p>
              
              <p className="text-gray-700 mb-6">
                These Terms of Service ("Terms") govern your use of the YourVideoAgent platform 
                ("Service") operated by YourVideoAgent ("us," "we," or "our"). By accessing or 
                using our Service, you agree to be bound by these Terms.
              </p>

              <h2 className="text-2xl font-semibold text-gray-900 mt-8 mb-4">1. Acceptance of Terms</h2>
              <p className="text-gray-700 mb-6">
                By creating an account or using our Service, you acknowledge that you have read, 
                understood, and agree to be bound by these Terms and our Privacy Policy. If you 
                do not agree to these Terms, you may not use our Service.
              </p>

              <h2 className="text-2xl font-semibold text-gray-900 mt-8 mb-4">2. Description of Service</h2>
              <p className="text-gray-700 mb-4">
                YourVideoAgent provides an AI-powered interview platform that enables organizations to:
              </p>
              <ul className="list-disc pl-6 mb-6 text-gray-700">
                <li>Conduct automated interviews using AI bots</li>
                <li>Record and transcribe interview sessions</li>
                <li>Generate AI-powered insights and analytics</li>
                <li>Manage candidate assessments and evaluations</li>
                <li>Access reporting and performance metrics</li>
              </ul>

              <h2 className="text-2xl font-semibold text-gray-900 mt-8 mb-4">3. User Accounts</h2>
              <h3 className="text-xl font-medium text-gray-900 mt-6 mb-3">Account Registration</h3>
              <ul className="list-disc pl-6 mb-4 text-gray-700">
                <li>You must provide accurate and complete information when creating an account</li>
                <li>You are responsible for maintaining the security of your account credentials</li>
                <li>You must be at least 18 years old to create an account</li>
                <li>One person or entity may not maintain multiple accounts</li>
              </ul>

              <h3 className="text-xl font-medium text-gray-900 mt-6 mb-3">Account Security</h3>
              <ul className="list-disc pl-6 mb-6 text-gray-700">
                <li>You are responsible for all activities that occur under your account</li>
                <li>You must immediately notify us of any unauthorized access</li>
                <li>We reserve the right to suspend accounts that violate these Terms</li>
              </ul>

              <h2 className="text-2xl font-semibold text-gray-900 mt-8 mb-4">4. Acceptable Use</h2>
              <p className="text-gray-700 mb-4">You agree not to use the Service to:</p>
              <ul className="list-disc pl-6 mb-6 text-gray-700">
                <li>Violate any applicable laws or regulations</li>
                <li>Infringe on intellectual property rights</li>
                <li>Upload malicious code or conduct security attacks</li>
                <li>Harass, abuse, or discriminate against individuals</li>
                <li>Collect personal information without consent</li>
                <li>Interfere with the Service's operation or other users' access</li>
                <li>Use the Service for any unlawful or fraudulent purpose</li>
              </ul>

              <h2 className="text-2xl font-semibold text-gray-900 mt-8 mb-4">5. Content and Data</h2>
              <h3 className="text-xl font-medium text-gray-900 mt-6 mb-3">Your Content</h3>
              <ul className="list-disc pl-6 mb-4 text-gray-700">
                <li>You retain ownership of content you upload to the Service</li>
                <li>You grant us a license to use your content to provide the Service</li>
                <li>You are responsible for ensuring you have rights to all uploaded content</li>
                <li>You must comply with applicable privacy and data protection laws</li>
              </ul>

              <h3 className="text-xl font-medium text-gray-900 mt-6 mb-3">Interview Data</h3>
              <ul className="list-disc pl-6 mb-6 text-gray-700">
                <li>Interview recordings and transcripts are processed to provide AI insights</li>
                <li>You must obtain appropriate consent from interview participants</li>
                <li>Data may be stored and processed by our third-party service providers</li>
                <li>You can request data deletion in accordance with our Privacy Policy</li>
              </ul>

              <h2 className="text-2xl font-semibold text-gray-900 mt-8 mb-4">6. Payment Terms</h2>
              <h3 className="text-xl font-medium text-gray-900 mt-6 mb-3">Subscription Plans</h3>
              <ul className="list-disc pl-6 mb-4 text-gray-700">
                <li>Service is provided on a subscription basis with various plans available</li>
                <li>Subscription fees are billed in advance on a monthly or annual basis</li>
                <li>All payments are processed securely through Stripe</li>
                <li>Prices may change with 30 days' notice to existing subscribers</li>
              </ul>

              <h3 className="text-xl font-medium text-gray-900 mt-6 mb-3">Billing and Refunds</h3>
              <ul className="list-disc pl-6 mb-6 text-gray-700">
                <li>Payment is due upon subscription renewal</li>
                <li>Failure to pay may result in service suspension or termination</li>
                <li>Refunds are provided in accordance with our refund policy</li>
                <li>You may cancel your subscription at any time through your account settings</li>
              </ul>

              <h2 className="text-2xl font-semibold text-gray-900 mt-8 mb-4">7. Third-Party Services</h2>
              <p className="text-gray-700 mb-4">
                Our Service integrates with third-party providers including AWS, Stripe, Recall.ai, 
                and Google Gemini. Your use of these integrated services is subject to their 
                respective terms and privacy policies:
              </p>
              <ul className="list-disc pl-6 mb-6 text-gray-700">
                <li><a href="https://aws.amazon.com/service-terms/" className="text-blue-600 hover:underline" target="_blank" rel="noopener noreferrer">AWS Service Terms</a></li>
                <li><a href="https://stripe.com/legal/ssa" className="text-blue-600 hover:underline" target="_blank" rel="noopener noreferrer">Stripe Services Agreement</a></li>
                <li><a href="https://www.recall.ai/terms-of-service" className="text-blue-600 hover:underline" target="_blank" rel="noopener noreferrer">Recall.ai Terms of Service</a></li>
                <li><a href="https://policies.google.com/terms" className="text-blue-600 hover:underline" target="_blank" rel="noopener noreferrer">Google Terms of Service</a></li>
              </ul>

              <h2 className="text-2xl font-semibold text-gray-900 mt-8 mb-4">8. Intellectual Property</h2>
              <ul className="list-disc pl-6 mb-6 text-gray-700">
                <li>The Service and its original content are owned by YourVideoAgent</li>
                <li>Our trademarks and logos may not be used without permission</li>
                <li>You may not reverse engineer or attempt to extract source code</li>
                <li>We respect intellectual property rights and expect users to do the same</li>
              </ul>

              <h2 className="text-2xl font-semibold text-gray-900 mt-8 mb-4">9. Privacy and Data Protection</h2>
              <p className="text-gray-700 mb-6">
                Your privacy is important to us. Our collection and use of personal information 
                is governed by our Privacy Policy, which is incorporated into these Terms by reference. 
                By using the Service, you consent to the collection and use of information as 
                described in our Privacy Policy.
              </p>

              <h2 className="text-2xl font-semibold text-gray-900 mt-8 mb-4">10. Service Availability</h2>
              <ul className="list-disc pl-6 mb-6 text-gray-700">
                <li>We strive to maintain high service availability but cannot guarantee 100% uptime</li>
                <li>Scheduled maintenance will be announced in advance when possible</li>
                <li>We are not liable for service interruptions beyond our reasonable control</li>
                <li>Service level agreements may be available for enterprise plans</li>
              </ul>

              <h2 className="text-2xl font-semibold text-gray-900 mt-8 mb-4">11. Limitation of Liability</h2>
              <p className="text-gray-700 mb-6">
                TO THE MAXIMUM EXTENT PERMITTED BY LAW, YOURVIDEOAGENT SHALL NOT BE LIABLE FOR 
                ANY INDIRECT, INCIDENTAL, SPECIAL, CONSEQUENTIAL, OR PUNITIVE DAMAGES, INCLUDING 
                BUT NOT LIMITED TO LOSS OF PROFITS, DATA, OR USE, ARISING OUT OF OR RELATING TO 
                YOUR USE OF THE SERVICE.
              </p>

              <h2 className="text-2xl font-semibold text-gray-900 mt-8 mb-4">12. Indemnification</h2>
              <p className="text-gray-700 mb-6">
                You agree to indemnify and hold harmless YourVideoAgent from any claims, losses, 
                or damages arising out of your use of the Service, violation of these Terms, or 
                infringement of any third-party rights.
              </p>

              <h2 className="text-2xl font-semibold text-gray-900 mt-8 mb-4">13. Termination</h2>
              <ul className="list-disc pl-6 mb-6 text-gray-700">
                <li>You may terminate your account at any time</li>
                <li>We may suspend or terminate accounts that violate these Terms</li>
                <li>Upon termination, your access to the Service will cease</li>
                <li>Data deletion requests will be honored in accordance with our Privacy Policy</li>
              </ul>

              <h2 className="text-2xl font-semibold text-gray-900 mt-8 mb-4">14. Governing Law</h2>
              <p className="text-gray-700 mb-6">
                These Terms are governed by and construed in accordance with the laws of [Your Jurisdiction], 
                without regard to conflict of law principles. Any disputes shall be resolved in the 
                courts of [Your Jurisdiction].
              </p>

              <h2 className="text-2xl font-semibold text-gray-900 mt-8 mb-4">15. Changes to Terms</h2>
              <p className="text-gray-700 mb-6">
                We reserve the right to modify these Terms at any time. We will notify users of 
                material changes via email or through the Service. Your continued use of the Service 
                after changes become effective constitutes acceptance of the new Terms.
              </p>

              <h2 className="text-2xl font-semibold text-gray-900 mt-8 mb-4">16. Contact Information</h2>
              <p className="text-gray-700 mb-4">
                If you have questions about these Terms, please contact us:
              </p>
              <div className="bg-gray-50 p-4 rounded-lg">
                <p className="text-gray-700">
                  <strong>Email:</strong> legal@yourvideoagent.com<br />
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

export default TermsOfServicePage;
