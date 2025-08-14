import { describe, it, expect, vi } from 'vitest'
import { screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { render } from '../test/test-utils'
import App from '../App'

// Mock the BotConfigurationService
vi.mock('../services/botConfigurationService')

// Mock other services that might be used
vi.mock('../hooks/useAuth', () => ({
  useAuth: () => ({
    user: { id: '1', email: 'test@example.com' },
    isAuthenticated: true,
    login: vi.fn(),
    logout: vi.fn()
  })
}))

describe('App Integration', () => {
  it('should render the main layout', () => {
    render(<App />)
    
    expect(screen.getByRole('main')).toBeInTheDocument()
  })

  it('should navigate to bot configuration page', async () => {
    const user = userEvent.setup()
    render(<App />)

    // Look for bot configuration navigation link
    const botConfigLink = screen.getByRole('link', { name: /bot configuration/i })
    await user.click(botConfigLink)

    await waitFor(() => {
      expect(screen.getByRole('heading', { name: /bot email configuration/i })).toBeInTheDocument()
    })
  })

  it('should handle route not found', async () => {
    // Navigate to non-existent route
    window.history.pushState({}, '', '/non-existent-route')
    
    render(<App />)

    // Should show 404 or redirect to home
    expect(screen.getByRole('main')).toBeInTheDocument()
  })
})
