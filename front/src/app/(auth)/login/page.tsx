'use client'

import { useState } from 'react'
import { useForm } from 'react-hook-form'
import { zodResolver } from '@hookform/resolvers/zod'
import { z } from 'zod'
import { useRouter } from 'next/navigation'
import { toast } from 'sonner'
import { Loader2, Mail, KeyRound } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { useAuthStore } from '@/stores/auth.store'
import { authApi } from '@/api/services/auth'

// ─── Schemas ─────────────────────────────────────────────────────────────────

const passwordSchema = z.object({
  email: z.string().min(1, 'Email is required').email('Please enter a valid email'),
  password: z.string().min(1, 'Password is required'),
})

const otpRequestSchema = z.object({
  email: z.string().min(1, 'Email is required').email('Please enter a valid email'),
})

const otpVerifySchema = z.object({
  code: z.string().length(6, 'OTP must be 6 digits').regex(/^\d{6}$/, 'OTP must contain only digits'),
})

type PasswordFormData = z.infer<typeof passwordSchema>
type OtpRequestFormData = z.infer<typeof otpRequestSchema>
type OtpVerifyFormData = z.infer<typeof otpVerifySchema>

// ─── Login Page ───────────────────────────────────────────────────────────────

export default function LoginPage() {
  const router = useRouter()
  const { setAuth, rememberMe, setRememberMe } = useAuthStore()

  const [activeTab, setActiveTab] = useState<'password' | 'otp'>('password')
  const [otpSent, setOtpSent] = useState(false)
  const [otpEmail, setOtpEmail] = useState('')
  const [isSubmitting, setIsSubmitting] = useState(false)
  const [loginError, setLoginError] = useState<string | null>(null)

  // Password login form
  const passwordForm = useForm<PasswordFormData>({
    resolver: zodResolver(passwordSchema),
  })

  // OTP request form
  const otpRequestForm = useForm<OtpRequestFormData>({
    resolver: zodResolver(otpRequestSchema),
  })

  // OTP verify form
  const otpVerifyForm = useForm<OtpVerifyFormData>({
    resolver: zodResolver(otpVerifySchema),
  })

  // ── Password login ──────────────────────────────────────────────────────────

  const onPasswordSubmit = async (data: PasswordFormData) => {
    setIsSubmitting(true)
    setLoginError(null)
    try {
      const body = await authApi.login(data.email, data.password)
      setAuth(body.accessToken, body.refreshToken, body.user, rememberMe)
      toast.success('Login successful')
      router.replace('/files')
    } catch (err: unknown) {
      const message =
        (err as { message?: string })?.message ?? 'Login failed. Please check your credentials.'
      setLoginError(message)
      toast.error(message)
    } finally {
      setIsSubmitting(false)
    }
  }

  // ── OTP request ─────────────────────────────────────────────────────────────

  const onOtpRequest = async (data: OtpRequestFormData) => {
    setIsSubmitting(true)
    setLoginError(null)
    try {
      const body = await authApi.requestOtp(data.email)
      toast.success(body.message ?? 'OTP sent to your email')
      setOtpEmail(data.email)
      setOtpSent(true)
    } catch (err: unknown) {
      const message = (err as { message?: string })?.message ?? 'Failed to send OTP'
      setLoginError(message)
      toast.error(message)
    } finally {
      setIsSubmitting(false)
    }
  }

  // ── OTP verify ──────────────────────────────────────────────────────────────

  const onOtpVerify = async (data: OtpVerifyFormData) => {
    setIsSubmitting(true)
    setLoginError(null)
    try {
      const body = await authApi.verifyOtp(otpEmail, data.code)
      setAuth(body.accessToken, body.refreshToken, body.user, rememberMe)
      toast.success('Login successful')
      router.replace('/files')
    } catch (err: unknown) {
      const message = (err as { message?: string })?.message ?? 'OTP verification failed'
      setLoginError(message)
      toast.error(message)
    } finally {
      setIsSubmitting(false)
    }
  }

  return (
    <Card className="w-full max-w-md">
      <CardHeader className="space-y-1 text-center">
        <CardTitle className="text-2xl font-bold">Sign In</CardTitle>
        <CardDescription>Sign in to Minisource Storage</CardDescription>
      </CardHeader>
      <CardContent>
        <Tabs value={activeTab} onValueChange={(v) => { setActiveTab(v as 'password' | 'otp'); setLoginError(null) }}>
          <TabsList className="grid w-full grid-cols-2">
            <TabsTrigger value="password" className="gap-2">
              <KeyRound className="h-4 w-4" />
              Password
            </TabsTrigger>
            <TabsTrigger value="otp" className="gap-2">
              <Mail className="h-4 w-4" />
              OTP
            </TabsTrigger>
          </TabsList>

          {/* ── Password tab ── */}
          <TabsContent value="password" className="mt-4">
            <form onSubmit={passwordForm.handleSubmit(onPasswordSubmit)} className="space-y-4" noValidate>
              <div className="space-y-2">
                <Label htmlFor="pw-email">Email</Label>
                <Input
                  id="pw-email"
                  type="email"
                  placeholder="you@example.com"
                  autoComplete="email"
                  {...passwordForm.register('email')}
                  error={passwordForm.formState.errors.email?.message}
                />
              </div>
              <div className="space-y-2">
                <Label htmlFor="pw-password">Password</Label>
                <Input
                  id="pw-password"
                  type="password"
                  placeholder="Enter your password"
                  autoComplete="current-password"
                  {...passwordForm.register('password')}
                  error={passwordForm.formState.errors.password?.message}
                />
              </div>

              <div className="flex items-center gap-2">
                <input
                  id="remember-me"
                  type="checkbox"
                  checked={rememberMe}
                  onChange={(e) => setRememberMe(e.target.checked)}
                  className="h-4 w-4 cursor-pointer rounded border-gray-300 text-primary focus:ring-primary"
                />
                <label htmlFor="remember-me" className="cursor-pointer select-none text-sm">
                  Remember me
                </label>
              </div>

              {loginError && (
                <p className="text-sm text-destructive">{loginError}</p>
              )}

              <Button type="submit" className="w-full" disabled={isSubmitting}>
                {isSubmitting && <Loader2 className="mr-2 h-4 w-4 animate-spin" />}
                Sign In
              </Button>
            </form>
          </TabsContent>

          {/* ── OTP tab ── */}
          <TabsContent value="otp" className="mt-4">
            {!otpSent ? (
              <form onSubmit={otpRequestForm.handleSubmit(onOtpRequest)} className="space-y-4" noValidate>
                <div className="space-y-2">
                  <Label htmlFor="otp-email">Email</Label>
                  <Input
                    id="otp-email"
                    type="email"
                    placeholder="you@example.com"
                    autoComplete="email"
                    {...otpRequestForm.register('email')}
                    error={otpRequestForm.formState.errors.email?.message}
                  />
                  <p className="text-xs text-muted-foreground">
                    We&apos;ll send a 6-digit code to this email
                  </p>
                </div>

                <div className="flex items-center gap-2">
                  <input
                    id="remember-me-otp"
                    type="checkbox"
                    checked={rememberMe}
                    onChange={(e) => setRememberMe(e.target.checked)}
                    className="h-4 w-4 cursor-pointer rounded border-gray-300 text-primary focus:ring-primary"
                  />
                  <label htmlFor="remember-me-otp" className="cursor-pointer select-none text-sm">
                    Remember me
                  </label>
                </div>

                {loginError && (
                  <p className="text-sm text-destructive">{loginError}</p>
                )}

                <Button type="submit" className="w-full" disabled={isSubmitting}>
                  {isSubmitting && <Loader2 className="mr-2 h-4 w-4 animate-spin" />}
                  Send OTP
                </Button>
              </form>
            ) : (
              <form onSubmit={otpVerifyForm.handleSubmit(onOtpVerify)} className="space-y-4" noValidate>
                <p className="text-sm text-muted-foreground">
                  Enter the 6-digit code sent to <span className="font-medium">{otpEmail}</span>
                </p>
                <div className="space-y-2">
                  <Label htmlFor="otp-code">OTP Code</Label>
                  <Input
                    id="otp-code"
                    type="text"
                    inputMode="numeric"
                    maxLength={6}
                    placeholder="000000"
                    className="text-center text-2xl tracking-widest"
                    autoComplete="one-time-code"
                    {...otpVerifyForm.register('code')}
                    error={otpVerifyForm.formState.errors.code?.message}
                  />
                </div>

                {loginError && (
                  <p className="text-sm text-destructive">{loginError}</p>
                )}

                <Button type="submit" className="w-full" disabled={isSubmitting}>
                  {isSubmitting && <Loader2 className="mr-2 h-4 w-4 animate-spin" />}
                  Verify &amp; Sign In
                </Button>
                <Button
                  type="button"
                  variant="ghost"
                  className="w-full"
                  onClick={() => { setOtpSent(false); setLoginError(null); otpVerifyForm.reset() }}
                >
                  Change email
                </Button>
              </form>
            )}
          </TabsContent>
        </Tabs>
      </CardContent>
    </Card>
  )
}
