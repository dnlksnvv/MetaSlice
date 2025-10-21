import './globals.css';

export const metadata = {
  title: 'MetaSlicer - 3D Слайсер',
  description: 'Слайсер для 3D-печати',
}

export default function RootLayout({
  children,
}: {
  children: React.ReactNode
}) {
  return (
    <html lang="ru">
      <body>{children}</body>
    </html>
  )
}
