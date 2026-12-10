import { FormEvent, useState } from 'react';
import { Head, Link, useForm } from '@inertiajs/react';
import { Icon } from '../../components/Icons';
import { Button, Field, TextInput } from '../../components/ui';
import { AuthLayout } from '../../components/AuthLayout';

export default function Login() {
    const [visible, setVisible] = useState(false);
    const form = useForm({ email: '', password: '', remember: false });

    function submit(event: FormEvent) {
        event.preventDefault();
        form.post('/login', {
            onFinish: () => form.reset('password'),
        });
    }

    return (
        <>
            <Head title="Sign in" />
            <AuthLayout
                headline="Your files, in motion."
                blurb="Everything you own, one calm surface. Upload, organise, and share without leaving the flow."
            >
                <div className="vd-auth-form">
                    <div className="mb-6">
                        <h2 className="vd-heading">Sign in to VeloDrive</h2>
                        <p className="vd-caption mt-1">Welcome back. Enter your details to continue.</p>
                    </div>

                    <form onSubmit={submit} className="flex flex-col gap-4" noValidate>
                        <Field label="Email" error={form.errors.email}>
                            {(id) => (
                                <TextInput
                                    id={id}
                                    type="email"
                                    autoComplete="email"
                                    autoFocus
                                    invalid={Boolean(form.errors.email)}
                                    value={form.data.email}
                                    onChange={(event) => form.setData('email', event.target.value)}
                                />
                            )}
                        </Field>

                        <Field label="Password" error={form.errors.password}>
                            {(id) => (
                                <div className="relative">
                                    <TextInput
                                        id={id}
                                        type={visible ? 'text' : 'password'}
                                        autoComplete="current-password"
                                        invalid={Boolean(form.errors.password)}
                                        value={form.data.password}
                                        onChange={(event) => form.setData('password', event.target.value)}
                                    />
                                    <button
                                        type="button"
                                        className="vd-input-trail"
                                        aria-label={visible ? 'Hide password' : 'Show password'}
                                        onClick={() => setVisible((value) => !value)}
                                    >
                                        <Icon name={visible ? 'eye-off' : 'eye'} size={18} />
                                    </button>
                                </div>
                            )}
                        </Field>

                        <label className="flex items-center gap-2">
                            <input
                                type="checkbox"
                                checked={form.data.remember}
                                onChange={(event) => form.setData('remember', event.target.checked)}
                            />
                            <span className="vd-body">Remember me</span>
                        </label>

                        <Button type="submit" block disabled={form.processing} className="mt-1">
                            {form.processing ? 'Signing in…' : 'Sign in'}
                        </Button>
                    </form>

                    <p className="vd-caption mt-5 text-center">
                        New to VeloDrive?{' '}
                        <Link href="/register" className="vd-link">
                            Create an account
                        </Link>
                    </p>
                </div>
            </AuthLayout>
        </>
    );
}
