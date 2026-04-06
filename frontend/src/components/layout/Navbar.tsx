import { useAuth } from '../../context/AuthContext'

export default function Navbar() {
  const { user, logout } = useAuth()

  return (
    <nav className="bg-lokaia-900 text-white px-6 py-3 flex items-center justify-between shadow-md">
      <div className="flex items-center gap-3">
        <h1 className="text-xl font-bold tracking-tight">Lokaia</h1>
        <span className="text-lokaia-100 text-sm hidden sm:block">Real Estate Intelligence</span>
      </div>
      {user && (
        <div className="flex items-center gap-4">
          <div className="text-sm">
            <span className="text-gray-300">{user.email}</span>
            {user.subscription_status === 'ACTIVE' && (
              <span className="ml-2 px-2 py-0.5 bg-green-500 text-white text-xs rounded-full font-medium">
                Premium
              </span>
            )}
            {user.subscription_status === 'GRACE_PERIOD' && (
              <span className="ml-2 px-2 py-0.5 bg-yellow-500 text-white text-xs rounded-full font-medium">
                Grace Period
              </span>
            )}
          </div>
          <button
            onClick={logout}
            className="text-sm text-gray-300 hover:text-white transition-colors"
          >
            Sign Out
          </button>
        </div>
      )}
    </nav>
  )
}
