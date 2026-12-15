const reportWebVitals = (onPerfEntry) => {
    if (typeof onPerfEntry === 'function') {
        import('web-vitals')
            .then(({ onCLS, onFID, onFCP, onLCP, onTTFB }) => {
                onCLS(onPerfEntry)
                onFID(onPerfEntry)
                onFCP(onPerfEntry)
                onLCP(onPerfEntry)
                onTTFB(onPerfEntry)
            })
            .catch((error) => console.error('cannot load web-vitals', error))
    }
}

export default reportWebVitals
