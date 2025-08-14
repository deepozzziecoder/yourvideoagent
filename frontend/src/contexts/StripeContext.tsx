import React, { createContext, useContext } from 'react';
import { loadStripe, type Stripe } from '@stripe/stripe-js';

const StripeContext = createContext<{
  stripe: Promise<Stripe | null>;
} | null>(null);

interface StripeProviderProps {
  children: React.ReactNode;
  publishableKey: string;
}

export const StripeProvider: React.FC<StripeProviderProps> = ({
  children,
  publishableKey,
}) => {
  const stripe = loadStripe(publishableKey);

  return (
    <StripeContext.Provider value={{ stripe }}>
      {children}
    </StripeContext.Provider>
  );
};

export const useStripeContext = () => {
  const context = useContext(StripeContext);
  if (!context) {
    throw new Error('useStripeContext must be used within a StripeProvider');
  }
  return context;
};
