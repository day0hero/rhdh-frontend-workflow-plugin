import React from 'react';
import { render, screen } from '@testing-library/react';
import { RequestPortalPage } from './RequestPortalPage';

describe('RequestPortalPage', () => {
  it('renders the request portal form', () => {
    render(<RequestPortalPage />);
    expect(screen.getByText('Request Portal')).toBeInTheDocument();
    expect(screen.getByLabelText('Title')).toBeInTheDocument();
    expect(screen.getByLabelText('Description')).toBeInTheDocument();
    expect(screen.getByLabelText('Requestor')).toBeInTheDocument();
  });
});
