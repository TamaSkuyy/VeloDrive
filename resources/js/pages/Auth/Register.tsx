import { FormEvent, useState } from 'react';
import { Head, Link, useForm } from '@inertiajs/react';
import { Icon } from '../../components/Icons';
import { Button, Field, TextInput } from '../../components/ui';
import { AuthLayout } from '../../components/AuthLayout';

export default function Register() {
    const [visible, setVisible] = useState(false);
    const form = useForm({ name: '', email: '', password: '', password_confirmation: '' });

    function submit(event: FormEvent) {
        event.preventDefault();
        form.post('/register', {
            onFinish: () => form.reset('password', 'password_confirmation'),
        });
    }

    return (
        <>
            <Head title="Create account" />
            <AuthLayout
                headline="Everything you own, in one calm place."
                blurb="Create your account and start uploading. Your files stay private until you share them."
            >
                <div className="vd-auth-form">
                    <div className="mb-6">
                        <h2 className="vd-heading">Create your account</h2>
                        <p className="vd-caption mt-1">A few details and you’re in.</p>
                    </div>

                    <form onSubmit={submit} className="flex flex-col gap-4" noValidate>
                        <Field label="Name" error={form.errors.name}>
                            {(id) => (
                                <TextInput
                                    id={id}
                                    autoComplete="name"
                                    autoFocus
                                    invalid={Boolean(form.errors.name)}
                                    value={form.data.name}
                                    onChange={(event) => form.setData('name', event.target.value)}
                                />
                            )}
                        </Field>

                        <Field label="Email" error={form.errors.email}>
                            {(id) => (
                                <TextInput
                                    id={id}
                                    type="email"
                                    autoComplete="email"
                                    invalid={Boolean(form.errors.email)}
                                    value={form.data.email}
                                    onChange={(event) => form.setData('email', event.target.value)}
                                />
                            )}
                        </Field>

                        <Field label="Password" error={form.errors.password} hint="At least 8 characters.">
                            {(id) => (
                                <div className="relative">
                                    <TextInput
                                        id={id}
                                        type={visible ? 'text' : 'password'}
                                        autoComplete="new-password"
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

                        <Field label="Confirm password" error={form.errors.password_confirmation}>
                            {(id) => (
                                <TextInput
                                    id={id}
                                    type={visible ? 'text' : 'password'}
                                    autoComplete="new-password"
                                    invalid={Boolean(form.errors.password_confirmation)}
                                    value={form.data.password_confirmation}
                                    onChange={(event) => form.setData('password_confirmation', event.target.value)}
                                />
                            )}
                        </Field>

                        <Button type="submit" block disabled={form.processing} className="mt-1">
                            {form.processing ? 'Creating account…' : 'Create account'}
                        </Button>
                    </form>

                    <p className="vd-caption mt-5 text-center">
                        Already have an account?{' '}
                        <Link href="/login" className="vd-link">
                            Sign in
                        </Link>
                    </p>
                </div>
            </AuthLayout>
        </>
    );
}
