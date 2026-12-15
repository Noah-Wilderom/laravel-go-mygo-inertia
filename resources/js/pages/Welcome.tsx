import { Head, Link } from '@inertiajs/react';

const links = [
    {
        label: 'Laravel Go documentation',
        href: 'https://laravel.com/go/docs',
        icon: 'M12 6Q8 3 2 5V19Q8 17 12 20Q16 17 22 19V5Q16 3 12 6V20',
    },
    {
        label: 'Inertia React guide',
        href: 'https://inertiajs.com/docs/v3/installation/client-side-setup',
        icon: 'M4 4H20Q22 4 22 6V18Q22 20 20 20H4Q2 20 2 18V6Q2 4 4 4ZM2 9H22M6 6.5H6.1M9 6.5H9.1',
    },
    {
        label: 'Laravel MyGo package',
        href: 'https://github.com/Noah-Wilderom/laravel-mygo',
        icon: 'M7 7L2 12L7 17M17 7L22 12L17 17M14 4L10 20',
    },
];

type Props = { name: string; laravelVersion: string; mygoVersion: string };

export default function Welcome({ name, laravelVersion, mygoVersion }: Props) {
    return (
        <main>
            <Head title={name} />
            <Link href="/" className="mark" aria-label="Home" />
            <h1>{name}</h1>
            <p>Your Inertia + React desktop app is ready.</p>
            <nav aria-label="Resources">
                {links.map(({ label, href, icon }) => (
                    <a key={href} href={href} target="_blank" rel="noopener noreferrer">
                        <svg viewBox="0 0 24 24" aria-hidden="true"><path d={icon} /></svg>
                        {label}
                        <svg viewBox="0 0 24 24" aria-hidden="true"><path d="M6 18L18 6M7 6H18V17" /></svg>
                    </a>
                ))}
            </nav>
            <footer>Laravel Go {laravelVersion} <span>·</span> MyGo {mygoVersion}</footer>
        </main>
    );
}
