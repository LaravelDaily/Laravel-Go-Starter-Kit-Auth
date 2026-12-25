import { Form, Head, usePage } from '@inertiajs/react';
import TextLink from '@/components/text-link';
import { Button } from '@/components/ui/button';
import { Spinner } from '@/components/ui/spinner';

export default function VerifyEmail() {
    const { status } = usePage().props;

    return (
        <>
            <Head title="Email verification" />

            {status && <div className="mb-4 text-center text-sm font-medium text-green-600">{status}</div>}

            <Form action="/email/verification-notification" method="post" className="space-y-6 text-center">
                {({ processing }) => (
                    <>
                        <Button type="submit" disabled={processing} variant="secondary">
                            {processing && <Spinner />}
                            Resend verification email
                        </Button>

                        <TextLink href="/logout" method="post" as="button" className="mx-auto block text-sm">
                            Log out
                        </TextLink>
                    </>
                )}
            </Form>
        </>
    );
}

VerifyEmail.layout = {
    title: 'Email verification',
    description: 'Please verify your email address by clicking on the link we just emailed to you.',
};
