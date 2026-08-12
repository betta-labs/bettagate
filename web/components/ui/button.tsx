import React from 'react';

export interface ButtonProps extends React.ButtonHTMLAttributes<HTMLButtonElement> {}

export const Button: React.FC<ButtonProps> = ({ children, ...props }) => {
  return (
    <button style={{ padding: '8px 16px', borderRadius: '4px', cursor: 'pointer' }} {...props}>
      {children}
    </button>
  );
};
