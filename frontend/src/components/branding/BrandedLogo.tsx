import React from 'react';
import { Mic } from 'lucide-react';
import { useBranding } from '../../contexts/BrandingContext';

interface BrandedLogoProps {
  size?: 'sm' | 'md' | 'lg';
  showText?: boolean;
  className?: string;
}

const BrandedLogo: React.FC<BrandedLogoProps> = ({ 
  size = 'md', 
  showText = true,
  className = '' 
}) => {
  const { branding } = useBranding();

  const sizeClasses = {
    sm: {
      icon: 'w-6 h-6',
      text: 'text-lg',
      container: 'space-x-2'
    },
    md: {
      icon: 'w-8 h-8',
      text: 'text-xl',
      container: 'space-x-2'
    },
    lg: {
      icon: 'w-12 h-12',
      text: 'text-3xl',
      container: 'space-x-3'
    }
  };

  const sizeConfig = sizeClasses[size];

  return (
    <div className={`flex items-center ${sizeConfig.container} ${className}`}>
      {/* Logo Image or Icon */}
      {branding?.logoLightUrl ? (
        <img
          src={branding.logoLightUrl}
          alt={branding.platformName}
          className={`${sizeConfig.icon} object-contain`}
        />
      ) : (
        <div 
          className={`${sizeConfig.icon} rounded-lg flex items-center justify-center`}
          style={{ backgroundColor: branding?.brandColors.primary || '#3b82f6' }}
        >
          <Mic className={`${size === 'sm' ? 'w-4 h-4' : size === 'md' ? 'w-5 h-5' : 'w-7 h-7'} text-white`} />
        </div>
      )}
      
      {/* Platform Name */}
      {showText && (
        <span 
          className={`${sizeConfig.text} font-bold text-gray-900`}
          style={{ 
            color: branding?.brandColors.primary || '#1f2937'
          }}
        >
          {branding?.platformName || 'YourVideoAgent'}
        </span>
      )}
    </div>
  );
};

export default BrandedLogo;
