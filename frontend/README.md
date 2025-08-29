# Status Page Frontend

A modern, responsive status page application built with Next.js, TypeScript, and Tailwind CSS.

## Features

- **Real-time Updates**: WebSocket integration for live status updates
- **Responsive Design**: Mobile-first design with Tailwind CSS
- **Admin Panel**: Create and manage services and incidents
- **Status Monitoring**: Visual status indicators for all services
- **Incident Management**: Track and update incident statuses

## Tech Stack

- **Framework**: Next.js 14 with App Router
- **Language**: TypeScript
- **Styling**: Tailwind CSS
- **UI Components**: Radix UI primitives
- **State Management**: React hooks and Zustand
- **Real-time**: WebSocket integration
- **Deployment**: Vercel

## Getting Started

### Prerequisites

- Node.js 18+ 
- npm or yarn

### Installation

1. Install dependencies:
```bash
npm install
```

2. Set up environment variables:
```bash
# Create .env.local file
NEXT_PUBLIC_API_URL=http://localhost:8080
```

3. Run the development server:
```bash
npm run dev
```

4. Open [http://localhost:3000](http://localhost:3000) in your browser.

## Development

### Project Structure

```
frontend/
├── app/                    # Next.js app directory
│   ├── globals.css        # Global styles
│   ├── layout.tsx         # Root layout
│   └── page.tsx           # Home page
├── components/             # React components
│   ├── StatusPage.tsx     # Main status page
│   └── AdminPanel.tsx     # Admin interface
├── hooks/                  # Custom hooks
│   └── useWebSocket.ts    # WebSocket hook
├── package.json            # Dependencies
├── tailwind.config.js      # Tailwind configuration
└── vercel.json            # Vercel deployment config
```

### Available Scripts

- `npm run dev` - Start development server
- `npm run build` - Build for production
- `npm run start` - Start production server
- `npm run lint` - Run ESLint

## Deployment

### Vercel Deployment

1. Push your code to GitHub
2. Connect your repository to Vercel
3. Set environment variables in Vercel dashboard
4. Deploy automatically on push

### Environment Variables

Set these in your Vercel dashboard:

- `NEXT_PUBLIC_API_URL` - Your backend API URL

## API Integration

The frontend communicates with the Go backend through:

- REST API endpoints for CRUD operations
- WebSocket connection for real-time updates
- Proxy configuration for local development

## Customization

### Styling

- Modify `tailwind.config.js` for theme customization
- Update `globals.css` for custom CSS variables
- Use Tailwind utility classes for component styling

### Components

- Extend existing components in the `components/` directory
- Add new UI primitives using Radix UI
- Implement additional hooks for business logic

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests if applicable
5. Submit a pull request

## License

MIT License - see LICENSE file for details
