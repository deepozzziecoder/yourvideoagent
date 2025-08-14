import { describe, it, expect, beforeEach, afterEach, vi } from 'vitest'
import { screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { render } from '../../test/test-utils'
import BotConfigurationPage from '../../pages/BotConfigurationPage'

// Mock API responses for integration testing
describe('Bot Configuration Integration Tests', () => {
  let mockFetch: any

  beforeEach(() => {
    mockFetch = vi.fn()
    global.fetch = mockFetch
  })

  afterEach(() => {
    vi.restoreAllMocks()
  })

  it('should complete full configuration flow', async () => {
    const user = userEvent.setup()

    // Mock initial load (no existing config)
    mockFetch.mockResolvedValueOnce({
      ok: false,
      status: 404
    })

    render(<BotConfigurationPage />)

    await waitFor(() => {
      expect(screen.getByLabelText(/bot email address/i)).toBeInTheDocument()
    })

    // Fill out the form
    await user.type(screen.getByLabelText(/bot email address/i), 'testbot@company.com')
    await user.type(screen.getByLabelText(/bot name/i), 'Company Interview Bot')
    await user.type(screen.getByLabelText(/bot display name/i), 'Interview Assistant')
    
    // Select email provider
    await user.selectOptions(screen.getByLabelText(/email provider/i), 'gmail')
    
    await user.type(screen.getByLabelText(/email username/i), 'testbot@company.com')
    await user.type(screen.getByLabelText(/email password/i), 'secure-password-123')

    // Mock successful creation
    const mockCreateResponse = {
      id: '123e4567-e89b-12d3-a456-426614174000',
      bot_email: 'testbot@company.com',
      bot_name: 'Company Interview Bot',
      bot_display_name: 'Interview Assistant',
      email_provider: 'gmail',
      email_username: 'testbot@company.com',
      imap_host: 'imap.gmail.com',
      imap_port: 993,
      imap_use_ssl: true,
      auto_join_meetings: true,
      email_check_interval_minutes: 5,
      meeting_url_patterns: ['meet.google.com', 'zoom.us'],
      subject_keywords: ['meeting', 'interview', 'call']
    }

    mockFetch.mockResolvedValueOnce({
      ok: true,
      json: async () => mockCreateResponse
    })

    // Submit the form
    const saveButton = screen.getByRole('button', { name: /configuration/i })
    await user.click(saveButton)

    await waitFor(() => {
      expect(mockFetch).toHaveBeenCalledWith(
        expect.stringContaining('/api/organizations/'),
        expect.objectContaining({
          method: 'POST',
          headers: expect.objectContaining({
            'Content-Type': 'application/json'
          }),
          body: expect.stringContaining('testbot@company.com')
        })
      )
    })

    // Should show success message
    await waitFor(() => {
      expect(screen.getByText(/configuration saved successfully/i)).toBeInTheDocument()
    })
  })

  it('should test connection after configuration', async () => {
    const user = userEvent.setup()

    // Mock existing configuration load
    const mockConfig = {
      id: '123e4567-e89b-12d3-a456-426614174000',
      bot_email: 'testbot@company.com',
      bot_name: 'Company Interview Bot',
      email_provider: 'gmail',
      email_username: 'testbot@company.com',
      imap_host: 'imap.gmail.com',
      imap_port: 993,
      imap_use_ssl: true,
      auto_join_meetings: true,
      email_check_interval_minutes: 5
    }

    mockFetch.mockResolvedValueOnce({
      ok: true,
      json: async () => mockConfig
    })

    render(<BotConfigurationPage />)

    await waitFor(() => {
      expect(screen.getByDisplayValue('testbot@company.com')).toBeInTheDocument()
    })

    // Mock successful connection test
    mockFetch.mockResolvedValueOnce({
      ok: true,
      json: async () => ({
        success: true,
        message: 'IMAP connection successful. Found 5 unread emails.'
      })
    })

    // Test connection
    const testButton = screen.getByRole('button', { name: /test connection/i })
    await user.click(testButton)

    await waitFor(() => {
      expect(mockFetch).toHaveBeenCalledWith(
        expect.stringContaining('/test'),
        expect.objectContaining({
          method: 'POST'
        })
      )
    })

    await waitFor(() => {
      expect(screen.getByText(/imap connection successful/i)).toBeInTheDocument()
    })
  })

  it('should display email monitoring statistics', async () => {
    const user = userEvent.setup()

    // Mock existing configuration
    const mockConfig = {
      id: '123e4567-e89b-12d3-a456-426614174000',
      bot_email: 'testbot@company.com',
      bot_name: 'Company Interview Bot'
    }

    mockFetch.mockResolvedValueOnce({
      ok: true,
      json: async () => mockConfig
    })

    render(<BotConfigurationPage />)

    await waitFor(() => {
      expect(screen.getByRole('tab', { name: /monitoring/i })).toBeInTheDocument()
    })

    // Switch to monitoring tab
    const monitoringTab = screen.getByRole('tab', { name: /monitoring/i })
    await user.click(monitoringTab)

    // Mock stats and logs
    mockFetch
      .mockResolvedValueOnce({
        ok: true,
        json: async () => ({
          total_emails: 42,
          meetings_detected: 12,
          meetings_joined: 10,
          last_check: new Date().toISOString(),
          success_rate: 83.3
        })
      })
      .mockResolvedValueOnce({
        ok: true,
        json: async () => ({
          logs: [
            {
              id: '1',
              timestamp: new Date().toISOString(),
              action: 'email_processed',
              details: 'Meeting invitation detected and processed',
              success: true
            },
            {
              id: '2',
              timestamp: new Date(Date.now() - 3600000).toISOString(),
              action: 'meeting_joined',
              details: 'Successfully joined Zoom meeting',
              success: true
            }
          ],
          total: 2,
          page: 1,
          limit: 10
        })
      })

    await waitFor(() => {
      expect(screen.getByText('42')).toBeInTheDocument() // Total emails
      expect(screen.getByText('12')).toBeInTheDocument() // Meetings detected
      expect(screen.getByText('10')).toBeInTheDocument() // Meetings joined
    })

    // Should display activity logs
    await waitFor(() => {
      expect(screen.getByText(/meeting invitation detected/i)).toBeInTheDocument()
      expect(screen.getByText(/successfully joined zoom meeting/i)).toBeInTheDocument()
    })
  })

  it('should handle API errors gracefully', async () => {
    const user = userEvent.setup()

    // Mock initial load failure
    mockFetch.mockRejectedValueOnce(new Error('Network error'))

    render(<BotConfigurationPage />)

    await waitFor(() => {
      expect(screen.getByText(/failed to load/i)).toBeInTheDocument()
    })

    // Should still allow form interaction
    expect(screen.getByLabelText(/bot email address/i)).toBeInTheDocument()
  })

  it('should validate form before submission', async () => {
    const user = userEvent.setup()

    // Mock no existing config
    mockFetch.mockResolvedValueOnce({
      ok: false,
      status: 404
    })

    render(<BotConfigurationPage />)

    await waitFor(() => {
      expect(screen.getByLabelText(/bot email address/i)).toBeInTheDocument()
    })

    // Try to submit empty form
    const saveButton = screen.getByRole('button', { name: /save configuration|update configuration/i })
    await user.click(saveButton)

    // Should show validation errors
    await waitFor(() => {
      expect(screen.getByText(/bot email is required/i)).toBeInTheDocument()
    })

    // Should not make API call
    expect(mockFetch).toHaveBeenCalledTimes(1) // Only initial load
  })

  it('should update configuration successfully', async () => {
    const user = userEvent.setup()

    // Mock existing configuration
    const mockConfig = {
      id: '123e4567-e89b-12d3-a456-426614174000',
      bot_email: 'oldbot@company.com',
      bot_name: 'Old Bot Name',
      email_provider: 'gmail'
    }

    mockFetch.mockResolvedValueOnce({
      ok: true,
      json: async () => mockConfig
    })

    render(<BotConfigurationPage />)

    await waitFor(() => {
      expect(screen.getByDisplayValue('oldbot@company.com')).toBeInTheDocument()
    })

    // Update the bot name
    const nameInput = screen.getByLabelText(/bot name/i)
    await user.clear(nameInput)
    await user.type(nameInput, 'Updated Bot Name')

    // Mock successful update
    mockFetch.mockResolvedValueOnce({
      ok: true,
      json: async () => ({
        ...mockConfig,
        bot_name: 'Updated Bot Name'
      })
    })

    // Submit the update
    const saveButton = screen.getByRole('button', { name: /save configuration|update configuration/i })
    await user.click(saveButton)

    await waitFor(() => {
      expect(mockFetch).toHaveBeenCalledWith(
        expect.stringContaining('/123e4567-e89b-12d3-a456-426614174000'),
        expect.objectContaining({
          method: 'PUT',
          body: expect.stringContaining('Updated Bot Name')
        })
      )
    })

    await waitFor(() => {
      expect(screen.getByText(/configuration updated successfully/i)).toBeInTheDocument()
    })
  })
})
