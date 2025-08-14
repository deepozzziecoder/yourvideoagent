import { describe, it, expect, vi } from 'vitest'
import { render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import BotConfigurationPage from '../pages/BotConfigurationPage'

// Mock the botConfigurationService to avoid API calls
vi.mock('../services/botConfigurationService', () => ({
  default: {
    getBotConfiguration: vi.fn().mockResolvedValue(null),
    createBotConfiguration: vi.fn(),
    updateBotConfiguration: vi.fn(),
    testConnection: vi.fn(),
    getEmailStats: vi.fn(),
    getEmailLogs: vi.fn(),
  },
  BotConfigurationService: {
    getProviderConfigs: vi.fn().mockReturnValue({
      gmail: {
        name: 'Gmail',
        imap_host: 'imap.gmail.com',
        imap_port: 993,
        imap_use_ssl: true,
        smtp_host: 'smtp.gmail.com',
        smtp_port: 587,
        smtp_use_ssl: false,
        help_text: 'Use an App Password instead of your regular password for security.'
      },
      outlook: {
        name: 'Outlook/Hotmail',
        imap_host: 'outlook.office365.com',
        imap_port: 993,
        imap_use_ssl: true,
        smtp_host: 'smtp-mail.outlook.com',
        smtp_port: 587,
        smtp_use_ssl: false,
        help_text: 'Make sure IMAP is enabled in your Outlook settings.'
      },
      imap: {
        name: 'Custom IMAP',
        imap_host: '',
        imap_port: 993,
        imap_use_ssl: true,
        smtp_host: '',
        smtp_port: 587,
        smtp_use_ssl: false,
        help_text: 'Enter your email provider\'s IMAP and SMTP settings.'
      },
      exchange: {
        name: 'Exchange Server',
        imap_host: '',
        imap_port: 993,
        imap_use_ssl: true,
        smtp_host: '',
        smtp_port: 587,
        smtp_use_ssl: false,
        help_text: 'Contact your IT department for Exchange server settings.'
      }
    }),
    getDefaultMeetingPatterns: vi.fn().mockReturnValue([
      'https://zoom.us/j/*',
      'https://meet.google.com/*',
      'https://teams.microsoft.com/*'
    ]),
    getDefaultSubjectKeywords: vi.fn().mockReturnValue([
      'interview',
      'meeting',
      'call',
      'demo'
    ])
  }
}))

describe('Bot Configuration Integration', () => {
  it('should render the bot configuration page without errors', async () => {
    render(<BotConfigurationPage />)
    
    // Wait for loading to finish
    await waitFor(() => {
      expect(screen.queryByText('Loading bot configuration...')).not.toBeInTheDocument()
    })
    
    // Check that key elements are present
    expect(screen.getByText('Bot Email Configuration')).toBeInTheDocument()
    expect(screen.getByLabelText(/bot email address/i)).toBeInTheDocument()
    expect(screen.getByLabelText(/bot name/i)).toBeInTheDocument()
    expect(screen.getByLabelText(/email provider/i)).toBeInTheDocument()
    expect(screen.getByRole('button', { name: /save configuration/i })).toBeInTheDocument()
  })

  it('should show form validation', async () => {
    render(<BotConfigurationPage />)
    const user = userEvent.setup()
    
    // Wait for loading to finish
    await waitFor(() => {
      expect(screen.queryByText('Loading bot configuration...')).not.toBeInTheDocument()
    })
    
    // Try to submit without filling required fields
    const saveButton = screen.getByRole('button', { name: /save configuration/i })
    await user.click(saveButton)
    
    // Should show validation error
    await waitFor(() => {
      expect(screen.getByText(/bot email is required/i)).toBeInTheDocument()
    })
  })

  it('should validate email format', async () => {
    render(<BotConfigurationPage />)
    const user = userEvent.setup()
    
    // Wait for loading to finish
    await waitFor(() => {
      expect(screen.queryByText('Loading bot configuration...')).not.toBeInTheDocument()
    })
    
    // Enter invalid email
    const emailInput = screen.getByLabelText(/bot email address/i)
    await user.type(emailInput, 'invalid-email')
    
    const saveButton = screen.getByRole('button', { name: /save configuration/i })
    await user.click(saveButton)
    
    // Should show email format validation error
    await waitFor(() => {
      expect(screen.getByText(/invalid email format/i)).toBeInTheDocument()
    })
  })
})
