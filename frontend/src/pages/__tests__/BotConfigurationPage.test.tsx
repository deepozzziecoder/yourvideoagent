import { describe, it, expect, beforeEach, vi } from 'vitest'
import { screen, waitFor, fireEvent } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { render } from '../../test/test-utils'
import BotConfigurationPage from '../BotConfigurationPage'
import { BotConfigurationService } from '../../services/botConfigurationService'

// Mock the service
vi.mock('../../services/botConfigurationService')

const mockBotConfigurationService = vi.mocked(BotConfigurationService)

describe('BotConfigurationPage', () => {
  let mockService: any

  beforeEach(() => {
    mockService = {
      getBotConfiguration: vi.fn(),
      createBotConfiguration: vi.fn(),
      updateBotConfiguration: vi.fn(),
      deleteBotConfiguration: vi.fn(),
      testConnection: vi.fn(),
      getEmailStats: vi.fn(),
      getEmailLogs: vi.fn(),
      getProviderConfig: vi.fn(),
      getDefaultMeetingPatterns: vi.fn(),
      getDefaultSubjectKeywords: vi.fn(),
    }

    mockBotConfigurationService.mockImplementation(() => mockService)

    // Mock default helper method returns
    mockService.getProviderConfig.mockReturnValue({
      imap_host: 'imap.gmail.com',
      imap_port: 993,
      imap_use_ssl: true,
      smtp_host: 'smtp.gmail.com',
      smtp_port: 587,
      smtp_use_ssl: true
    })

    mockService.getDefaultMeetingPatterns.mockReturnValue([
      'meet.google.com',
      'zoom.us',
      'teams.microsoft.com'
    ])

    mockService.getDefaultSubjectKeywords.mockReturnValue([
      'meeting',
      'interview',
      'call'
    ])
  })

  describe('Initial Load', () => {
    it('should render save configuration|update configuration form when no existing config', async () => {
      mockService.getBotConfiguration.mockRejectedValue(new Error('Not found'))

      render(<BotConfigurationPage />)

      await waitFor(() => {
        expect(screen.getByRole('heading', { name: /bot email save configuration|update configuration/i })).toBeInTheDocument()
      })

      expect(screen.getByLabelText(/bot email address/i)).toBeInTheDocument()
      expect(screen.getByLabelText(/bot name/i)).toBeInTheDocument()
      expect(screen.getByLabelText(/email provider/i)).toBeInTheDocument()
    })

    it('should load existing save configuration|update configuration', async () => {
      const mockConfig = {
        id: '1',
        bot_email: 'bot@example.com',
        bot_name: 'Test Bot',
        bot_display_name: 'Test Bot Display',
        email_provider: 'gmail',
        email_username: 'bot@example.com',
        imap_host: 'imap.gmail.com',
        imap_port: 993,
        imap_use_ssl: true,
        auto_join_meetings: true,
        email_check_interval_minutes: 5,
        meeting_url_patterns: ['meet.google.com'],
        subject_keywords: ['meeting']
      }

      mockService.getBotConfiguration.mockResolvedValue(mockConfig)

      render(<BotConfigurationPage />)

      await waitFor(() => {
        expect(screen.getByDisplayValue('bot@example.com')).toBeInTheDocument()
      })

      expect(screen.getByDisplayValue('Test Bot')).toBeInTheDocument()
      expect(screen.getByDisplayValue('Test Bot Display')).toBeInTheDocument()
    })

    it('should show loading state initially', () => {
      mockService.getBotConfiguration.mockImplementation(() => new Promise(() => {})) // Never resolves

      render(<BotConfigurationPage />)

      expect(screen.getByText(/loading/i)).toBeInTheDocument()
    })
  })

  describe('Form Interactions', () => {
    beforeEach(() => {
      mockService.getBotConfiguration.mockRejectedValue(new Error('Not found'))
    })

    it('should update provider-specific fields when provider changes', async () => {
      const user = userEvent.setup()
      render(<BotConfigurationPage />)

      await waitFor(() => {
        expect(screen.getByLabelText(/email provider/i)).toBeInTheDocument()
      })

      const providerSelect = screen.getByLabelText(/email provider/i)
      await user.selectOptions(providerSelect, 'outlook')

      expect(mockService.getProviderConfig).toHaveBeenCalledWith('outlook')
    })

    it('should validate required fields', async () => {
      const user = userEvent.setup()
      render(<BotConfigurationPage />)

      await waitFor(() => {
        expect(screen.getByRole('button', { name: /save configuration|update configuration/i })).toBeInTheDocument()
      })

      const saveButton = screen.getByRole('button', { name: /save configuration|update configuration/i })
      await user.click(saveButton)

      await waitFor(() => {
        expect(screen.getByText(/bot email is required/i)).toBeInTheDocument()
      })
    })

    it('should validate email format', async () => {
      const user = userEvent.setup()
      render(<BotConfigurationPage />)

      await waitFor(() => {
        expect(screen.getByLabelText(/bot email address/i)).toBeInTheDocument()
      })

      const emailInput = screen.getByLabelText(/bot email address/i)
      await user.type(emailInput, 'invalid-email')

      const saveButton = screen.getByRole('button', { name: /save configuration|update configuration/i })
      await user.click(saveButton)

      await waitFor(() => {
        expect(screen.getByText(/invalid email format/i)).toBeInTheDocument()
      })
    })

    it('should handle form submission successfully', async () => {
      const user = userEvent.setup()
      mockService.createBotConfiguration.mockResolvedValue({
        id: '1',
        bot_email: 'test@example.com',
        bot_name: 'Test Bot'
      })

      render(<BotConfigurationPage />)

      await waitFor(() => {
        expect(screen.getByLabelText(/bot email address/i)).toBeInTheDocument()
      })

      // Fill out the form
      await user.type(screen.getByLabelText(/bot email address/i), 'test@example.com')
      await user.type(screen.getByLabelText(/bot name/i), 'Test Bot')
      await user.type(screen.getByLabelText(/email username/i), 'test@example.com')
      await user.type(screen.getByLabelText(/email password/i), 'password123')

      const saveButton = screen.getByRole('button', { name: /save configuration|update configuration/i })
      await user.click(saveButton)

      await waitFor(() => {
        expect(mockService.createBotConfiguration).toHaveBeenCalledWith(
          expect.any(String),
          expect.objectContaining({
            bot_email: 'test@example.com',
            bot_name: 'Test Bot',
            email_username: 'test@example.com',
            email_password: 'password123'
          })
        )
      })
    })
  })

  describe('Connection Testing', () => {
    it('should test connection successfully', async () => {
      const user = userEvent.setup()
      const mockConfig = {
        id: '1',
        bot_email: 'bot@example.com',
        bot_name: 'Test Bot'
      }

      mockService.getBotConfiguration.mockResolvedValue(mockConfig)
      mockService.testConnection.mockResolvedValue({
        success: true,
        message: 'Connection successful'
      })

      render(<BotConfigurationPage />)

      await waitFor(() => {
        expect(screen.getByRole('button', { name: /test connection/i })).toBeInTheDocument()
      })

      const testButton = screen.getByRole('button', { name: /test connection/i })
      await user.click(testButton)

      await waitFor(() => {
        expect(screen.getByText(/connection successful/i)).toBeInTheDocument()
      })

      expect(mockService.testConnection).toHaveBeenCalledWith(expect.any(String), '1')
    })

    it('should handle connection test failure', async () => {
      const user = userEvent.setup()
      const mockConfig = {
        id: '1',
        bot_email: 'bot@example.com',
        bot_name: 'Test Bot'
      }

      mockService.getBotConfiguration.mockResolvedValue(mockConfig)
      mockService.testConnection.mockResolvedValue({
        success: false,
        message: 'Invalid credentials'
      })

      render(<BotConfigurationPage />)

      await waitFor(() => {
        expect(screen.getByRole('button', { name: /test connection/i })).toBeInTheDocument()
      })

      const testButton = screen.getByRole('button', { name: /test connection/i })
      await user.click(testButton)

      await waitFor(() => {
        expect(screen.getByText(/invalid credentials/i)).toBeInTheDocument()
      })
    })
  })

  describe('Tab Navigation', () => {
    beforeEach(() => {
      const mockConfig = {
        id: '1',
        bot_email: 'bot@example.com',
        bot_name: 'Test Bot'
      }
      mockService.getBotConfiguration.mockResolvedValue(mockConfig)
    })

    it('should switch between tabs', async () => {
      const user = userEvent.setup()
      render(<BotConfigurationPage />)

      await waitFor(() => {
        expect(screen.getByRole('tab', { name: /monitoring/i })).toBeInTheDocument()
      })

      // Switch to monitoring tab
      const monitoringTab = screen.getByRole('tab', { name: /monitoring/i })
      await user.click(monitoringTab)

      expect(screen.getByRole('tabpanel')).toBeInTheDocument()
    })

    it('should load email stats when monitoring tab is selected', async () => {
      const user = userEvent.setup()
      mockService.getEmailStats.mockResolvedValue({
        total_emails: 25,
        meetings_detected: 5,
        meetings_joined: 3,
        last_check: new Date().toISOString(),
        success_rate: 60
      })

      render(<BotConfigurationPage />)

      await waitFor(() => {
        expect(screen.getByRole('tab', { name: /monitoring/i })).toBeInTheDocument()
      })

      const monitoringTab = screen.getByRole('tab', { name: /monitoring/i })
      await user.click(monitoringTab)

      await waitFor(() => {
        expect(mockService.getEmailStats).toHaveBeenCalled()
      })
    })

    it('should load email logs when monitoring tab is selected', async () => {
      const user = userEvent.setup()
      mockService.getEmailLogs.mockResolvedValue({
        logs: [
          {
            id: '1',
            timestamp: new Date().toISOString(),
            action: 'email_processed',
            details: 'Meeting detected',
            success: true
          }
        ],
        total: 1,
        page: 1,
        limit: 10
      })

      render(<BotConfigurationPage />)

      await waitFor(() => {
        expect(screen.getByRole('tab', { name: /monitoring/i })).toBeInTheDocument()
      })

      const monitoringTab = screen.getByRole('tab', { name: /monitoring/i })
      await user.click(monitoringTab)

      await waitFor(() => {
        expect(mockService.getEmailLogs).toHaveBeenCalled()
      })
    })
  })

  describe('Pattern Management', () => {
    beforeEach(() => {
      const mockConfig = {
        id: '1',
        bot_email: 'bot@example.com',
        bot_name: 'Test Bot',
        meeting_url_patterns: ['meet.google.com'],
        subject_keywords: ['meeting']
      }
      mockService.getBotConfiguration.mockResolvedValue(mockConfig)
    })

    it('should add new meeting URL pattern', async () => {
      const user = userEvent.setup()
      render(<BotConfigurationPage />)

      await waitFor(() => {
        expect(screen.getByRole('tab', { name: /patterns/i })).toBeInTheDocument()
      })

      const patternsTab = screen.getByRole('tab', { name: /patterns/i })
      await user.click(patternsTab)

      await waitFor(() => {
        expect(screen.getByLabelText(/add meeting url pattern/i)).toBeInTheDocument()
      })

      const patternInput = screen.getByLabelText(/add meeting url pattern/i)
      await user.type(patternInput, 'zoom.us')

      const addButton = screen.getByRole('button', { name: /add pattern/i })
      await user.click(addButton)

      expect(screen.getByText('zoom.us')).toBeInTheDocument()
    })

    it('should remove meeting URL pattern', async () => {
      const user = userEvent.setup()
      render(<BotConfigurationPage />)

      await waitFor(() => {
        expect(screen.getByRole('tab', { name: /patterns/i })).toBeInTheDocument()
      })

      const patternsTab = screen.getByRole('tab', { name: /patterns/i })
      await user.click(patternsTab)

      await waitFor(() => {
        expect(screen.getByText('meet.google.com')).toBeInTheDocument()
      })

      const removeButton = screen.getByLabelText(/remove.*meet\.google\.com/i)
      await user.click(removeButton)

      expect(screen.queryByText('meet.google.com')).not.toBeInTheDocument()
    })
  })

  describe('Error Handling', () => {
    it('should display error when save configuration|update configuration load fails', async () => {
      mockService.getBotConfiguration.mockRejectedValue(new Error('Server error'))

      render(<BotConfigurationPage />)

      await waitFor(() => {
        expect(screen.getByText(/failed to load save configuration|update configuration/i)).toBeInTheDocument()
      })
    })

    it('should display error when save fails', async () => {
      const user = userEvent.setup()
      mockService.getBotConfiguration.mockRejectedValue(new Error('Not found'))
      mockService.createBotConfiguration.mockRejectedValue(new Error('Save failed'))

      render(<BotConfigurationPage />)

      await waitFor(() => {
        expect(screen.getByLabelText(/bot email address/i)).toBeInTheDocument()
      })

      // Fill out minimal form
      await user.type(screen.getByLabelText(/bot email address/i), 'test@example.com')
      await user.type(screen.getByLabelText(/bot name/i), 'Test Bot')
      await user.type(screen.getByLabelText(/email username/i), 'test@example.com')
      await user.type(screen.getByLabelText(/email password/i), 'password')

      const saveButton = screen.getByRole('button', { name: /save configuration|update configuration/i })
      await user.click(saveButton)

      await waitFor(() => {
        expect(screen.getByText(/failed to save configuration|update configuration/i)).toBeInTheDocument()
      })
    })
  })
})
