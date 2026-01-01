# Report Engine

this service aimed for rewrite existing pdf report from js to golang. Current implementation of js is as follows:
``` js
@Post('generatePDFFromURLV4')
    async generatePDFFromURLV4(
        @Body() reqBody: GeneratePDFDto,
        @Res() res: Response
    ): Promise<string|void> {
        console.log("RUN generatePDFFromURLV3")

        const {url, name, options} = reqBody
        let responseType = reqBody.responseType || "link"
        let presignedUrl = reqBody.presignedUrl || null


        // let file = { url };

        // let args = [
        //     '--no-sandbox',
        //     '--disable-setuid-sandbox',
        //     '--disable-dev-shm-usage',
        //     '--remote-debugging-port=21222'
        //   ];

        let page
        try {
            // launch a new chrome instance
            // let browser
            const browserURL = 'http://127.0.0.1:21222'
            // try {
            //     browser = await puppeteer.connect({
            //         browserURL
            //     })
            //     console.log(`---[GENERATEPDF] => CONNECT KE INSTANCE PUPPETEER YANG AKTIF--- NAME: ${name}`)
            // } catch (error) {
            //     console.log(`---[GENERATEPDF] => BELUM ADA INSTANCE PUPPETEER YANG AKTIF--- NAME: ${name}`)
            // }

            // if (!browser) {
            //     console.log(`---[GENERATEPDF] => INIT INSTANCE PUPPETEER---NAME: ${name}`)
            //     browser = await puppeteer.launch({
            //         headless: true,
            //         args: args,
            //     })
            // }

            console.log(`---[GENERATEPDF] => TRIYNG CONNECT TO EXIST PUPPETEER --- NAME: ${name}`)

            const browser = await puppeteer.connect({
                browserURL
            })

            console.log(`---[GENERATEPDF] => SUCCESSFULL CONNECT TO EXIST PUPPETEER --- NAME: ${name}`)

            const context = await browser.createIncognitoBrowserContext();

            console.log(`---[GENERATEPDF] => SUCCESS CREATE INCOGNITO CONTEXT --- NAME: ${name}`)

            // create a new page
            page = await context.newPage()

            const pageAfterNewPage = {
                name,
                countPage: (await context.pages()).length,
                position: "AFTER NEW PAGE"
            }

            console.log("---[GENERATEPDF] => SUCCESS CREATE NEW PAGE PUPPETEER ---", {pageAfterNewPage})

            // set your html as the pages content
            const html = url
            await page.goto(html, {
                waitUntil: [ 'load', 'networkidle0'],
                timeout: 240000
            })

            console.log(`---[GENERATEPDF] => SUCCESS OPEN URL ${url} --- NAME: ${name}`)

            // create a pdf buffer
            const pdfBuffer = await page.pdf({
                format: 'A4',
                printBackground: true,
                timeout: 240000
            })

            console.log(`---[GENERATEPDF] => SUCCESS PRINT PDF --- NAME: ${name}`)

            //close page
            await page.close()

            const pageAfterPageClose = {
                name,
                countPage: (await context.pages()).length,
                position: "AFTER PAGE CLOSE"
            }

            console.log("---[GENERATEPDF] => SUCCESS CLOSE PAGE PUPPETEER ---",{pageAfterPageClose})

            await context.close()

            console.log("---[GENERATEPDF] => SUCCESS CLOSE CONTEXT --- NAME " + name)

            // if (pageAfterPageClose.countPage === 1) {
            //     console.log(`---[GENERATEPDF] => RUN CLOSE BROWSER --- NAME: ${name}`)
            //     // close the browser
            //     await browser.close()
            //     console.log(`---[GENERATEPDF] => SUCCESS CLOSE BROWSER --- NAME: ${name}`)
            // }


            if (responseType === "link") {
                console.log(`---[GENERATEPDF] => RUN UPLOAD TO S3 --- NAME: ${name}`)
                const responseS3 = await this.s3service.s3_upload(pdfBuffer,"report-engine-storage",name+".pdf","application/pdf")
                let location = responseS3.Location

                if (presignedUrl == true) {
                    const s3 = new AWS.S3({
                        accessKeyId: process.env.AWS_S3_ACCESS_KEY,
                        secretAccessKey: process.env.AWS_S3_KEY_SECRET,
                        region: 'ap-southeast-1'
                    });
                    const signedUrlParams = {
                        Bucket: "report-engine-storage",
                        Key: name + ".pdf",
                        Expires: 60 * 60 * 24 * 30
                    };
                    location = await s3.getSignedUrlPromise('getObject', signedUrlParams);
                }

                const result =  {
                    payload : { location },
                    timestamp: new Date().getTime()
                }
                res.json(result)
            } else if (responseType === "file") {
                console.log(`---[GENERATEPDF] => RUN SET PDF FOR RESPONSE FILE --- NAME: ${name}`)
                res.set({
                    'Content-Type': 'application/pdf',
                    'Content-Disposition': `attachment; filename=${name}.pdf`,
                    'Content-Length': pdfBuffer.length,
                })

                res.end(pdfBuffer)

            }
        } catch (error) {
            if (page){
                await page.close()
            }
            console.log(`---[GENERATEPDF] => ERROR DETECTED --- NAME: ${name}`)
            console.log({errorMessage: error?.message || "INTERNAL ERROR [FROM KODING)"});
            res.status(500).json({
                message: error?.message || "error tidak terdeteksi"
            })
        }
    }
```

The old way is using puppeteer to generate pdf from url. The go way is directly using https://github.com/chromedp/chromedp, found from
https://stackoverflow.com/a/68796203 , and why it might be credible: https://www.youtube.com/watch?v=_7pWCg94sKw