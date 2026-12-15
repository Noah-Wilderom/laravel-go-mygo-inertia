//go:build webview

package main

import (
	"testing"

	"github.com/Noah-Wilderom/laravel-mygo/desktoptest"
)

func TestMain(m *testing.M) {
	desktoptest.RunWebView(m, run)
}

func TestWelcomeVisit(t *testing.T) {
	result := desktoptest.Eval(t, `
    while (!document.querySelector('main h1')) {
        await new Promise(requestAnimationFrame);
    }
    const heading = document.querySelector('h1').textContent;
    const visit = new Promise(resolve => {
        document.addEventListener('inertia:success', event => {
            const { component, props } = event.detail.page;
            resolve(component === 'Welcome' && props.name === heading);
        }, { once: true });
    });
    document.querySelector('a[aria-label="Home"]').click();
    return await visit;
  `)
	if result != true {
		t.Fatalf("unexpected Inertia visit result: %v", result)
	}
}
